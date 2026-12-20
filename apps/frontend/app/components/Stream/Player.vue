<script setup lang="ts">
import 'vidstack/bundle'

import { useLocalStorage } from '@vueuse/core'
import { isHLSProvider } from 'vidstack'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import type { MediaProviderChangeEvent, VideoQuality } from 'vidstack'
import type { MediaPlayerElement } from 'vidstack/elements'

import { useChat } from '~/api/chat.js'
import { useStream } from '~/api/stream.js'
import { useLiveStreamSync } from '~/composables/use-live-stream-sync'
import { usePlayerStats } from '~/composables/use-player-stats'
import { useSettingsMenuSlot } from '~/composables/use-settings-menu-slot'
import { HLS_LIVE_CONFIG } from '~/utils/live-edge-sync'
import {
  formatBitrate,
  formatRendition,
  formatSeconds,
  formatSize
} from '~/utils/player-stats'

const { channelData } = useChat()
const { data: streamData } = useStream().useStreamState()

const player = ref<MediaPlayerElement | null>(null)

const liveSync = useLiveStreamSync(player)
const stats = usePlayerStats(player)

const isStatsOpen = useLocalStorage('streamx-player-video-stats', false, {
  initOnMounted: true
})

const statsButtonHost = useSettingsMenuSlot(player)

// dev runs the player against the local ome instance directly,
// production goes through traefik: /mtx/* -> ome:3333
const streamingServiceAddr = import.meta.env.DEV
  ? 'http://127.0.0.1:3334'
  : `${window.location.origin}/mtx`

const streamQualities = computed(
  () => streamData.value?.streamInfo?.qualities ?? []
)

const selectedStreamName = ref<string | null>(null)

watch(
  () => channelData.value?.fetchUserByName.name,
  () => {
    selectedStreamName.value = null
  }
)

const activeStreamQuality = computed(() => {
  const list = streamQualities.value
  if (list.length === 0) {
    return null
  }
  if (selectedStreamName.value) {
    const match = list.find((q) => q.streamName === selectedStreamName.value)
    if (match) {
      return match
    }
  }
  return list[0]
})

const activeStreamName = computed(
  () =>
    activeStreamQuality.value?.streamName ??
    channelData.value?.fetchUserByName.name ??
    null
)

const useMultiStreamQualities = computed(() => streamQualities.value.length > 1)

const src = computed(() => {
  if (
    !channelData.value ||
    !streamData.value?.streamInfo?.startedAt ||
    !activeStreamName.value
  ) {
    return null
  }
  return `${streamingServiceAddr}/app/${activeStreamName.value}/master.m3u8`
})

function onProviderChange(event: MediaProviderChangeEvent) {
  const provider = event.detail
  if (isHLSProvider(provider)) {
    provider.library = () => import('hls.js')
    provider.config = {
      ...HLS_LIVE_CONFIG,
      // hls.js starts auto quality from a bandwidth estimate capped at 5 Mbps
      // (abrEwmaDefaultEstimateMax), so it picks 720p even when the viewer can
      // handle the source rendition. Assume the top of the ladder is playable
      // and let ABR drop the level if the measured bandwidth can't keep up.
      abrEwmaDefaultEstimate: Number.POSITIVE_INFINITY
    }
  }
  liveSync.attachProvider(provider)
}

// a new source is a new timeline: drop pending corrections and pause state
watch(src, () => liveSync.reset())

const qualities = ref<VideoQuality[]>([])
const selectedQuality = ref<VideoQuality | null>(null)
const isAutoQuality = ref(true)
const isQualityMenuOpen = ref(false)

const sortedQualities = computed(() =>
  [...qualities.value].sort(
    (a, b) => b.height - a.height || (b.bitrate ?? 0) - (a.bitrate ?? 0)
  )
)

const hasQualityMenu = computed(
  () => useMultiStreamQualities.value || qualities.value.length > 1
)

const currentQualityLabel = computed(() => {
  if (useMultiStreamQualities.value && activeStreamQuality.value) {
    return activeStreamQuality.value.name
  }
  if (isAutoQuality.value || !selectedQuality.value) {
    return 'Auto'
  }
  return qualityLabel(selectedQuality.value).split(' · ')[0]
})

function streamQualityMeta(quality: (typeof streamQualities.value)[number]) {
  const parts: string[] = []
  if (quality.height) {
    const fps = quality.framerate ? Math.round(quality.framerate) : null
    const res = fps && fps > 30 ? `${quality.height}p${fps}` : `${quality.height}p`
    if (!quality.name.toLowerCase().startsWith(`${quality.height}p`)) {
      parts.push(res)
    } else if (fps && fps > 30 && !quality.name.includes(String(fps))) {
      parts.push(`${fps}fps`)
    }
  }
  if (quality.codec) {
    parts.push(quality.codec.toUpperCase())
  }
  if (quality.bitrate) {
    parts.push(`${(quality.bitrate / 1e6).toFixed(1)} Mbps`)
  }
  return parts.join(' · ')
}

function selectStreamQuality(streamName: string) {
  selectedStreamName.value = streamName
  isQualityMenuOpen.value = false
}

const playingRendition = computed(() =>
  formatRendition(stats.value.levelHeight, stats.value.levelFrameRate)
)

const qualityStatusLabel = computed(() => {
  if (isAutoQuality.value || !selectedQuality.value) {
    return playingRendition.value ? `Auto · ${playingRendition.value}` : 'Auto'
  }
  return playingRendition.value ?? currentQualityLabel.value
})

const statsRows = computed(() => {
  const value = stats.value
  return [
    ['Latency to broadcaster', formatSeconds(value.latency)],
    ['Target latency', formatSeconds(value.targetLatency)],
    ['Buffer size', formatSeconds(value.buffer)],
    [
      'Playback rate',
      value.playbackRate === null ? '—' : `${value.playbackRate.toFixed(2)}×`
    ],
    ['Quality', qualityStatusLabel.value],
    ['Video resolution', formatSize(value.videoSize)],
    ['Viewport', formatSize(value.viewportSize)],
    ['Rendition bitrate', formatBitrate(value.levelBitrate)],
    ['Bandwidth estimate', formatBitrate(value.bandwidthEstimate)],
    [
      'Dropped frames',
      value.droppedFrames === null
        ? '—'
        : `${value.droppedFrames} / ${value.totalFrames ?? 0}`
    ],
    ['Codecs', value.codecs ?? '—'],
    ['Protocol', value.protocol ?? '—']
  ] as const
})

function qualityLabel(quality: VideoQuality) {
  const height = quality.height ? `${quality.height}p` : 'Source'
  const bitrate = quality.bitrate
    ? ` · ${(quality.bitrate / 1e6).toFixed(1)} Mbps`
    : ''
  return `${height}${bitrate}`
}

function syncQualityState() {
  const list = player.value?.qualities
  if (!list) {
    return
  }
  qualities.value = list.toArray()
  selectedQuality.value = list.selected
  isAutoQuality.value = list.auto
}

function selectQuality(quality: VideoQuality) {
  quality.selected = true
  isQualityMenuOpen.value = false
  syncQualityState()
}

function selectAutoQuality() {
  player.value?.qualities.autoSelect()
  isQualityMenuOpen.value = false
  syncQualityState()
}

function attachQualityListeners(el: MediaPlayerElement) {
  el.qualities.addEventListener('change', syncQualityState)
  el.qualities.addEventListener('auto-change', syncQualityState)
  el.qualities.addEventListener('add', syncQualityState)
  el.qualities.addEventListener('remove', syncQualityState)
}

function detachQualityListeners(el: MediaPlayerElement) {
  el.qualities.removeEventListener('change', syncQualityState)
  el.qualities.removeEventListener('auto-change', syncQualityState)
  el.qualities.removeEventListener('add', syncQualityState)
  el.qualities.removeEventListener('remove', syncQualityState)
}

watch(player, (el, prevEl) => {
  if (prevEl) {
    detachQualityListeners(prevEl)
  }
  if (el) {
    attachQualityListeners(el)
    syncQualityState()
  }
})

onBeforeUnmount(() => {
  if (player.value) {
    detachQualityListeners(player.value)
  }
})
</script>

<template>
  <div
    v-if="!streamData?.streamInfo?.startedAt"
    class="flex items-center justify-center w-full h-full"
  >
    <div class="text-center">
      <div class="text-2xl font-bold text-accent-foreground">
        Stream is offline
      </div>
    </div>
  </div>

  <media-player
    ref="player"
    v-else-if="src"
    :src="src"
    class="overflow-hidden h-full w-full"
    storage="streamx-player-v3"
    :title="channelData?.fetchUserByName.name"
    playsInline
    autoPlay
    logLevel="debug"
    :controls="false"
    :live-edge-tolerance="4"
    streamType="ll-live"
    viewType="video"
    :loop="false"
    @pause="liveSync.onPause"
    @play="liveSync.onPlay"
    @provider-change="onProviderChange"
  >
    <media-provider />
    <media-video-layout />

    <Teleport :to="statsButtonHost">
      <button
        type="button"
        class="vds-button"
        :class="{ 'text-primary': isStatsOpen }"
        :aria-pressed="isStatsOpen"
        aria-label="Video stats"
        title="Video stats"
        @click="isStatsOpen = !isStatsOpen"
      >
        <Icon
          name="lucide:activity"
          class="vds-icon size-6"
        />
      </button>
    </Teleport>

    <div
      v-if="isStatsOpen"
      class="absolute left-2 top-2 z-20 max-h-[calc(100%-5rem)] max-w-[calc(100%-1rem)] overflow-auto rounded-md bg-black/80 text-xs text-white shadow-lg backdrop-blur"
      @click.stop
      @pointerdown.stop
      @dblclick.stop
    >
      <div
        class="flex items-center justify-between gap-4 border-b border-white/10 py-1 pl-3 pr-1"
      >
        <span class="font-semibold">Video stats</span>
        <button
          type="button"
          class="flex size-6 items-center justify-center rounded transition hover:bg-white/10"
          aria-label="Close video stats"
          @click="isStatsOpen = false"
        >
          <Icon
            name="lucide:x"
            class="size-3.5"
          />
        </button>
      </div>
      <table class="my-1 tabular-nums">
        <tbody>
          <tr
            v-for="[name, value] of statsRows"
            :key="name"
          >
            <th
              scope="row"
              class="whitespace-nowrap py-0.5 pl-3 pr-4 text-left font-normal text-white/70"
            >
              {{ name }}
            </th>
            <td class="whitespace-nowrap py-0.5 pr-3">
              {{ value }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div
      v-if="hasQualityMenu"
      class="quality-menu absolute right-2 top-2 z-20"
      :data-open="isQualityMenuOpen || undefined"
      @click.stop
      @pointerdown.stop
    >
      <button
        type="button"
        class="flex items-center gap-1 rounded-md bg-black/70 px-2 py-1 text-xs font-medium text-white backdrop-blur transition hover:bg-black/85"
        @click="isQualityMenuOpen = !isQualityMenuOpen"
      >
        <Icon
          name="lucide:settings-2"
          class="size-3.5"
        />
        {{ currentQualityLabel }}
      </button>

      <ul
        v-if="isQualityMenuOpen && useMultiStreamQualities"
        class="absolute right-0 top-8 min-w-48 overflow-hidden rounded-md border border-white/10 bg-black/90 py-1 text-xs text-white shadow-lg backdrop-blur"
      >
        <li
          v-for="quality of streamQualities"
          :key="quality.streamName"
        >
          <button
            type="button"
            class="flex w-full items-center justify-between gap-3 px-3 py-1.5 text-left transition hover:bg-white/10"
            :class="{
              'text-primary': activeStreamName === quality.streamName
            }"
            @click="selectStreamQuality(quality.streamName)"
          >
            <span class="flex flex-col">
              <span class="font-medium">{{ quality.name }}</span>
              <span
                v-if="streamQualityMeta(quality)"
                class="text-[11px] text-white/60"
              >
                {{ streamQualityMeta(quality) }}
              </span>
            </span>
            <Icon
              v-if="activeStreamName === quality.streamName"
              name="lucide:check"
              class="size-3.5 shrink-0"
            />
          </button>
        </li>
      </ul>

      <ul
        v-else-if="isQualityMenuOpen"
        class="absolute right-0 top-8 min-w-36 overflow-hidden rounded-md border border-white/10 bg-black/90 py-1 text-xs text-white shadow-lg backdrop-blur"
      >
        <li>
          <button
            type="button"
            class="flex w-full items-center justify-between gap-3 px-3 py-1.5 text-left transition hover:bg-white/10"
            :class="{ 'text-primary': isAutoQuality }"
            @click="selectAutoQuality"
          >
            Auto
            <Icon
              v-if="isAutoQuality"
              name="lucide:check"
              class="size-3.5"
            />
          </button>
        </li>

        <li
          v-for="quality of sortedQualities"
          :key="quality.id"
        >
          <button
            type="button"
            class="flex w-full items-center justify-between gap-3 px-3 py-1.5 text-left transition hover:bg-white/10"
            :class="{
              'text-primary':
                !isAutoQuality && selectedQuality?.id === quality.id
            }"
            @click="selectQuality(quality)"
          >
            {{ qualityLabel(quality) }}
            <Icon
              v-if="!isAutoQuality && selectedQuality?.id === quality.id"
              name="lucide:check"
              class="size-3.5"
            />
          </button>
        </li>
      </ul>
    </div>
  </media-player>
</template>

<style scoped>
/* the menu is a part of the player element, so it stays visible in fullscreen.
   mimic the default layout behaviour: hide it together with the controls. */
media-player:not([data-controls]) .quality-menu:not([data-open]) {
  opacity: 0;
  pointer-events: none;
}
</style>
