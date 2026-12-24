<script setup>
import {computed,ref} from 'vue'
import {ArrowDownToLine,Radio,Search,ScrollText,Settings2,Bell,Bot,Power,LogOut,Activity,Clock3} from '../icons'
import {useI18n} from '../i18n'
const {t}=useI18n()
const props=defineProps({activeView:{type:String,default:'downloads'},viewTitle:{type:String,default:''},version:{type:String,default:''},logoUrl:{type:String,default:''},totalSpeed:{type:String,default:'0 B/s'},speedText:{type:String,default:''},downloads:{type:Array,default:()=>[]},user:{type:Object,default:null},floodWaitCountdown:{type:Number,default:0},websocketConnected:{type:Boolean,default:false},settings:{type:Object,required:true},shutdownCountdown:{type:Number,default:0},message:{type:String,default:''},error:{type:String,default:''}})
const emit=defineEmits(['navigate','toggle-setting','shutdown-toggle','logout'])
const navigation=computed(()=>[{id:'downloads',label:t('nav.downloads'),icon:ArrowDownToLine},{id:'listener',label:t('nav.listener'),icon:Radio},{id:'scanner',label:t('nav.scanner'),icon:Search},{id:'logs',label:t('nav.logs'),icon:ScrollText},{id:'settings',label:t('nav.settings'),icon:Settings2}])
const openView=v=>emit('navigate',v)
const accountName=computed(()=>[props.user?.first_name,props.user?.last_name].filter(Boolean).join(' ').trim()|| (props.user?.username?`@${props.user.username}`:props.user?.phone||'Telegram'))
</script>
<template>
<div class="obsidian-workspace">

<div v-if="floodWaitCountdown>0" class="obsidian-flood-banner"><Clock3 :size="14"/> FLOOD_WAIT · {{floodWaitCountdown}}s</div>
<div class="or-app-body">
<nav class="or-rail" :aria-label="t('sidebar.controlPanel')">
 <div class="or-rail-brand" :title="'TelegramDL v'+version"><img :src="logoUrl" alt="TelegramDL" /></div>
 <button v-for="item in navigation" :key="item.id" type="button" :class="{active:activeView===item.id}" :title="item.label" :aria-label="item.label" @click="openView(item.id)"><component :is="item.icon" :size="19"/><span class="or-rail-indicator"></span></button>
 <div class="or-rail-spacer"></div>
 <button class="or-rail-quick-control" type="button" :class="{armed:settings.sound_notification}" :title="`${t('sidebar.soundLabel')} · ${settings.sound_notification?t('sidebar.stateOn'):t('sidebar.stateOff')}`" :aria-label="t('sidebar.soundLabel')" :aria-pressed="settings.sound_notification" @click="emit('toggle-setting','sound_notification')"><Bell :size="17"/></button>
 <button class="or-rail-quick-control" type="button" :class="{armed:settings.bot_notifications}" :title="`${t('sidebar.botLabel')} · ${settings.bot_notifications?t('sidebar.stateOn'):t('sidebar.stateOff')}`" :aria-label="t('sidebar.botLabel')" :aria-pressed="settings.bot_notifications" @click="emit('toggle-setting','bot_notifications')"><Bot :size="17"/></button>
 <button class="or-rail-quick-control" type="button" :class="{armed:settings.close_when_done}" :title="`${t('sidebar.closeLabel')} · ${settings.close_when_done?t('sidebar.stateOn'):t('sidebar.stateOff')}`" :aria-label="t('sidebar.closeLabel')" :aria-pressed="settings.close_when_done" @click="emit('toggle-setting','close_when_done')"><LogOut :size="17"/></button>
 <button class="or-rail-quick-control" type="button" :class="{armed:settings.minimize_to_tray}" :title="`${t('obsidian.systemTray')} · ${settings.minimize_to_tray?t('sidebar.stateOn'):t('sidebar.stateOff')}`" :aria-label="t('obsidian.systemTray')" :aria-pressed="settings.minimize_to_tray" @click="emit('toggle-setting','minimize_to_tray')"><Activity :size="17"/></button>
 <button class="or-rail-quick-control" type="button" :class="{armed:settings.shutdown_when_done,pending:shutdownCountdown>0}" :title="shutdownCountdown>0?t('sidebar.shutdownCountdown',{n:shutdownCountdown}):(settings.shutdown_when_done?t('sidebar.shutdownTipArmed'):t('sidebar.shutdownTipIdle'))" :aria-label="shutdownCountdown>0?t('sidebar.shutdownCountdown',{n:shutdownCountdown}):t('sidebar.shutdownLabel')" :aria-pressed="settings.shutdown_when_done" @click="emit('shutdown-toggle',{target:{checked:!settings.shutdown_when_done}})"><span v-if="shutdownCountdown>0" class="or-rail-shutdown-countdown" aria-hidden="true">{{shutdownCountdown}}s</span><Power v-else :size="17"/></button>
 <button class="or-rail-logout" type="button" :title="t('sidebar.logoutTip')" @click="emit('logout')"><LogOut :size="18"/></button>
</nav>

<main class="or-main-stage"><div class="or-stage-heading"><div><h1>{{viewTitle}}</h1></div><span v-if="activeView==='downloads'" class="or-stage-state or-stage-speed"><Activity :size="15"/>{{totalSpeed}}</span></div>
<div v-if="message" class="obsidian-toast success" role="status">{{message}}</div><div v-if="error" class="obsidian-toast error" role="alert">{{error}}</div><section class="obsidian-view-host"><slot/></section></main>

</div>
<footer class="obsidian-statusbar"><span class="status-service"><i :class="{offline:!websocketConnected}"></i>{{websocketConnected?t('sidebar.serviceConnected'):t('sidebar.serviceDisconnected')}}</span><span class="status-limit">{{t('sidebar.currentLimit')}}: {{settings.max_concurrent_downloads}} archivos</span><span class="status-speed-limit">{{Number(settings.speed_limit?.value)>0?`Velocidad de descarga: ${speedText}`:speedText}}</span><span class="status-total-speed"><Activity :size="13"/>{{totalSpeed}}</span><span class="obsidian-status-spacer"></span><span class="status-account" :title="accountName">{{accountName}}</span><span class="status-version">TelegramDL v{{version}}</span></footer>
</div>
</template>