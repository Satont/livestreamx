<script setup lang="ts">
import { ref, watch } from 'vue'

import { useProfile } from '@/api/profile.js'

const { useData, useUpdateMutation } = useProfile()
const { data: profile } = await useData()
const streamAddress = import.meta.client
  ? `rtmp://${window.location.hostname}/app`
  : ''
const updater = useUpdateMutation()

const form = ref<{
  sevenTvEmoteSetId?: string
}>({
  sevenTvEmoteSetId: undefined
})

watch(
  profile,
  (v) => {
    if (!v) return
    form.value.sevenTvEmoteSetId = v.userProfile.sevenTvEmoteSetId ?? undefined
  },
  { immediate: true }
)

const showStreamKey = ref(false)
function copyText(text: string) {
  navigator.clipboard.writeText(text)
  useToast().toast({
    title: 'Copied',
    variant: 'success'
  })
}

async function saveChanges() {
  const { error } = await updater.executeMutation({
    input: {
      sevenTvEmoteSetId: form.value.sevenTvEmoteSetId
    }
  })
  if (!error) {
    useToast().toast({
      title: 'Settings saved',
      description: 'Your settings have been saved successfully',
      variant: 'success'
    })
  }
}

const streamKey = computed(() => {
  const data = profile.value?.userProfile
  if (!data) {
    return ''
  }
  return `${data.name}?key=${data.streamKey}`
})

const qualityPresets = ['720p', '480p', '360p', 'h264'] as const
const qualitySuffix = ref('720p')

const sanitizedQualitySuffix = computed(() =>
  qualitySuffix.value.replace(/[^a-zA-Z0-9.-]/g, '').slice(0, 16)
)

const secondaryStreamKey = computed(() => {
  const data = profile.value?.userProfile
  if (!data || !sanitizedQualitySuffix.value) {
    return ''
  }
  return `${data.name}_${sanitizedQualitySuffix.value}?key=${data.streamKey}`
})
</script>

<template>
  <div
    class="container flex flex-col gap-4 mt-4"
    v-if="profile"
  >
    <div class="flex flex-col gap-4">
      <UiLabel for="streamServer">Stream server</UiLabel>
      <div class="w-full relative">
        <UiInput
          id="streamServer"
          v-model="streamAddress"
          @input.prevent
          class="pr-8"
          readonly
        />
        <UiButton
          size="xs"
          variant="ghost"
          @click="copyText(streamAddress)"
          class="absolute right-2 bottom-0 top-1.5"
        >
          <Icon
            name="lucide:copy"
            class="size-4"
          />
        </UiButton>
      </div>
    </div>

    <div class="flex flex-col gap-4">
      <UiLabel for="streamKey">Stream key</UiLabel>
      <div class="w-full relative">
        <UiInput
          id="streamKey"
          v-model="streamKey"
          :type="showStreamKey ? 'text' : 'password'"
          class="pr-8"
          @input.prevent
          readonly
        />
        <div class="absolute right-2 bottom-0 top-1.5 flex gap-0.5">
          <UiButton
            size="xs"
            variant="ghost"
            @click="copyText(streamKey)"
          >
            <Icon
              name="lucide:copy"
              class="size-4"
            />
          </UiButton>
          <UiButton
            size="xs"
            variant="ghost"
            @click="showStreamKey = !showStreamKey"
          >
            <Icon
              :name="showStreamKey ? 'lucide:eye-off' : 'lucide:eye'"
              class="size-4"
            />
          </UiButton>
        </div>
      </div>
    </div>

    <div class="flex flex-col gap-4">
      <UiLabel for="seventv"> SevenTV Emote Set ID </UiLabel>
      <UiInput
        id="seventv"
        v-model="form.sevenTvEmoteSetId"
        class="col-span-3"
        :maxlength="100"
      />
    </div>

    <UiButton
      @click="saveChanges"
      class="place-self-end w-max"
    >
      Save changes
    </UiButton>

    <div class="mt-2 flex flex-col gap-4 rounded-lg border bg-card p-4">
      <div class="flex flex-col gap-1">
        <div class="flex items-center gap-2 text-base font-semibold">
          <Icon
            name="lucide:layers"
            class="size-4 text-primary"
          />
          Multi-quality streaming (OBS Multi-RTMP)
        </div>
        <p class="text-sm text-muted-foreground">
          Server-side transcoding is disabled — your primary stream is delivered directly as
          <span class="font-medium text-foreground">Source</span>. To offer lower qualities (or an
          H.264 fallback alongside AV1/HEVC), push additional pre-encoded streams from your GPU
          using the
          <a
            href="https://github.com/sorayuki/obs-multi-rtmp"
            target="_blank"
            rel="noopener noreferrer"
            class="font-medium text-foreground underline underline-offset-4 hover:text-primary"
          >
            obs-multi-rtmp
          </a>
          plugin.
        </p>
      </div>

      <div class="flex flex-col gap-2">
        <UiLabel for="qualitySuffix">Quality label</UiLabel>
        <div class="flex flex-wrap items-center gap-2">
          <UiButton
            v-for="preset in qualityPresets"
            :key="preset"
            size="xs"
            :variant="qualitySuffix === preset ? 'default' : 'outline'"
            @click="qualitySuffix = preset"
          >
            {{ preset }}
          </UiButton>
          <UiInput
            id="qualitySuffix"
            v-model="qualitySuffix"
            placeholder="720p"
            :maxlength="16"
            class="h-8 w-36 text-sm"
          />
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <UiLabel for="secondaryStreamKey">
          Secondary stream key ({{ sanitizedQualitySuffix || 'label' }})
        </UiLabel>
        <div class="w-full relative">
          <UiInput
            id="secondaryStreamKey"
            :model-value="secondaryStreamKey"
            :type="showStreamKey ? 'text' : 'password'"
            class="pr-16"
            @input.prevent
            readonly
          />
          <div class="absolute right-2 bottom-0 top-1.5 flex gap-0.5">
            <UiButton
              size="xs"
              variant="ghost"
              :disabled="!secondaryStreamKey"
              @click="copyText(secondaryStreamKey)"
            >
              <Icon
                name="lucide:copy"
                class="size-4"
              />
            </UiButton>
            <UiButton
              size="xs"
              variant="ghost"
              @click="showStreamKey = !showStreamKey"
            >
              <Icon
                :name="showStreamKey ? 'lucide:eye-off' : 'lucide:eye'"
                class="size-4"
              />
            </UiButton>
          </div>
        </div>
      </div>

      <ol class="list-decimal space-y-1.5 pl-5 text-sm text-muted-foreground">
        <li>
          Keep your main OBS stream pointing to
          <code class="rounded bg-muted px-1 py-0.5 text-xs text-foreground">{{ streamAddress }}</code>
          with your primary stream key (<span class="font-medium text-foreground">Source</span>).
        </li>
        <li>
          In <span class="font-medium text-foreground">Multiple output</span> (<code class="rounded bg-muted px-1 py-0.5 text-xs text-foreground">obs-multi-rtmp</code>), add a new target with the same
          <span class="font-medium text-foreground">Stream server</span> and the secondary stream key above
          (<code class="rounded bg-muted px-1 py-0.5 text-xs text-foreground">&lt;channel&gt;_&lt;label&gt;?key=...</code>).
        </li>
        <li>
          Configure its Video Settings with a separate GPU encoder (e.g.
          <span class="font-medium text-foreground">1280×720 · 30 fps · H.264 · 2500 Kbps · Keyframe Interval 2s</span>).
          The quality selector will appear automatically in the player whenever 2 or more streams are live.
        </li>
      </ol>
    </div>
  </div>
</template>
