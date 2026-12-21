<script setup>
import {computed,ref} from 'vue'
import {ArrowDownToLine,Radio,Search,ScrollText,Settings2,Bell,Bot,Power,LogOut,Activity,Clock3,X} from '../icons'
import {useI18n} from '../i18n'
const {t}=useI18n()
const props=defineProps({activeView:{type:String,default:'downloads'},viewTitle:{type:String,default:''},version:{type:String,default:''},logoUrl:{type:String,default:''},totalSpeed:{type:String,default:'0 B/s'},floodWaitCountdown:{type:Number,default:0},websocketConnected:{type:Boolean,default:false},settings:{type:Object,required:true},shutdownCountdown:{type:Number,default:0},message:{type:String,default:''},error:{type:String,default:''}})
const emit=defineEmits(['navigate','toggle-setting','shutdown-toggle','logout'])
const quickControlsOpen=ref(false)
const navigation=computed(()=>[{id:'downloads',label:t('nav.downloads'),icon:ArrowDownToLine},{id:'listener',label:t('nav.listener'),icon:Radio},{id:'scanner',label:t('nav.scanner'),icon:Search},{id:'logs',label:t('nav.logs'),icon:ScrollText},{id:'settings',label:t('nav.settings'),icon:Settings2}])
const openView=v=>{quickControlsOpen.value=false;emit('navigate',v)}
</script>
<template>
<div class="obsidian-workspace">
<header class="or-topbar">
 <div class="or-brand"><span class="or-brand-mark"><img :src="logoUrl" alt="" /></span><svg viewBox="0 0 130 45" class="brand-svg or-brand-svg" aria-label="TelegramDL"><text x="0" y="18" class="brand-logo-text"><tspan class="b1">T</tspan><tspan class="b2">e</tspan><tspan class="b3">l</tspan><tspan class="b4">e</tspan><tspan class="b5">g</tspan><tspan class="b6">r</tspan><tspan class="b7">a</tspan><tspan class="b8">m</tspan><tspan class="brand-accent b9">D</tspan><tspan class="brand-accent b10">L</tspan></text><text x="0" y="38" class="brand-version-text" v-if="version"><tspan v-for="(char, i) in ('v' + version).split('')" :key="i" :class="'b' + (i + 1)">{{char}}</tspan></text></svg></div>
 <div class="or-topbar-context"><i></i><strong>{{viewTitle}}</strong></div>
 <div class="or-topbar-actions"><span class="or-connection" :class="{offline:!websocketConnected}"><i></i>{{websocketConnected?t('sidebar.serviceConnected'):t('sidebar.serviceDisconnected')}}</span><span class="or-top-speed"><Activity :size="14"/>{{totalSpeed}}</span><button class="or-top-icon" type="button" :title="t('obsidian.quickControls')" @click="quickControlsOpen=!quickControlsOpen"><Settings2 :size="17"/></button></div>
 <div v-if="quickControlsOpen" class="obsidian-quick-popover"><div class="obsidian-popover-heading"><strong>{{t('obsidian.quickControls')}}</strong><button type="button" @click="quickControlsOpen=false"><X :size="15"/></button></div>
 <button type="button" :class="{enabled:settings.sound_notification}" @click="emit('toggle-setting','sound_notification')"><Bell :size="15"/><span>{{t('sidebar.soundLabel')}}</span><b>{{settings.sound_notification?t('sidebar.stateOn'):t('sidebar.stateOff')}}</b></button>
 <button type="button" :class="{enabled:settings.bot_notifications}" @click="emit('toggle-setting','bot_notifications')"><Bot :size="15"/><span>{{t('sidebar.botLabel')}}</span><b>{{settings.bot_notifications?t('sidebar.stateOn'):t('sidebar.stateOff')}}</b></button>
 <button type="button" :class="{enabled:settings.close_when_done}" @click="emit('toggle-setting','close_when_done')"><LogOut :size="15"/><span>{{t('sidebar.closeLabel')}}</span><b>{{settings.close_when_done?t('sidebar.stateOn'):t('sidebar.stateOff')}}</b></button>
 <button type="button" :class="{enabled:settings.minimize_to_tray}" @click="emit('toggle-setting','minimize_to_tray')"><Activity :size="15"/><span>{{t('obsidian.systemTray')}}</span><b>{{settings.minimize_to_tray?t('sidebar.stateOn'):t('sidebar.stateOff')}}</b></button>
 <div class="obsidian-shutdown-row"><span><Power :size="15"/>{{t('sidebar.shutdownLabel')}}</span><label class="obsidian-switch"><input type="checkbox" :checked="settings.shutdown_when_done" @change="emit('shutdown-toggle',$event)"/><i></i></label></div><small v-if="shutdownCountdown>0">{{t('sidebar.shutdownCountdown',{n:shutdownCountdown})}}</small></div>
</header>
<div v-if="floodWaitCountdown>0" class="obsidian-flood-banner"><Clock3 :size="14"/> FLOOD_WAIT · {{floodWaitCountdown}}s</div>
<div class="or-app-body">
<nav class="or-rail" :aria-label="t('sidebar.controlPanel')"><button v-for="item in navigation" :key="item.id" type="button" :class="{active:activeView===item.id}" :title="item.label" :aria-label="item.label" @click="openView(item.id)"><component :is="item.icon" :size="19"/><span class="or-rail-indicator"></span></button><div class="or-rail-spacer"></div><button type="button" :title="t('sidebar.logoutTip')" @click="emit('logout')"><LogOut :size="18"/></button></nav>

<main class="or-main-stage"><div class="or-stage-heading"><div><span class="or-kicker">{{t('obsidian.workspace')}} / {{activeView.toUpperCase()}}</span><h1>{{viewTitle}}</h1></div><span class="or-stage-state"><i :class="{offline:!websocketConnected}"></i>{{websocketConnected?t('sidebar.serviceConnected'):t('sidebar.serviceDisconnected')}}</span></div>
<div v-if="message" class="obsidian-toast success">{{message}}</div><div v-if="error" class="obsidian-toast error">{{error}}</div><section class="obsidian-view-host"><slot/></section></main>

</div>
<footer class="obsidian-statusbar"><span><i :class="{offline:!websocketConnected}"></i>{{websocketConnected?t('sidebar.serviceConnected'):t('sidebar.serviceDisconnected')}}</span><span><Gauge :size="13"/>{{t('sidebar.currentLimit')}}: {{settings.max_concurrent_downloads}}</span><span><Activity :size="13"/>{{speedText}}</span><span class="obsidian-status-spacer"></span><span>{{settings.minimize_to_tray?t('obsidian.trayEnabled'):t('obsidian.trayDisabled')}}</span></footer>
</div>
</template>