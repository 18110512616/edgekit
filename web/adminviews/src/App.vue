<template>

  <div class="common-layout">
    <el-container>
      <el-header class="header" id="header" >
        <Pmenu class="menu"></Pmenu>
      </el-header>
      <el-container>
        <el-container class="body">
          <el-main id="pageContent">
            <Log v-if="global.currentPage.value=='#log'?true:false"></Log>
            <Status v-if="global.currentPage.value=='#status'?true:false"></Status>
            <Pset v-if="global.currentPage.value=='#set'?true:false"></Pset>
            <Login v-if="global.currentPage.value=='#login'?true:false"></Login>
            <DDNS v-if="global.currentPage.value=='#ddnstasklist'?true:false"></DDNS>
            <DDNSSet v-if="global.currentPage.value=='#ddnsset'?true:false"></DDNSSet>
            <ReverseProxy v-if="global.currentPage.value=='#reverseproxylist'?true:false"></ReverseProxy>
            <ACMECert v-if="global.currentPage.value=='#acmelist'?true:false"></ACMECert>
            <About v-if="global.currentPage.value=='#about'?true:false"></About>
          </el-main>
        </el-container>
      </el-container>
    </el-container>
  </div>
</template>



<script setup lang="ts">
import { inject } from 'vue'
import Status from './components/Status.vue'
import Log from './components/Log.vue';
import Pmenu from './components/Pmenu.vue';
import Pset from './components/PSet.vue';
import Login from './components/Login.vue';
import DDNS from './components/DDNS.vue';
import ReverseProxy from './components/ReverseProxy.vue';
import ACMECert from './components/ACMECert.vue';
import DDNSSet from './components/DDNSSet.vue';
import About from './components/About.vue';

const global:any = inject("global")
</script>


<style scoped>

#pageContent{
  margin:0;
  height: 95vh;
  overflow: hidden;
  padding-left: 1px;
  padding-right: 0px;
  width: 100%;
}

body{
  margin: 0;
  width:100%;
}


  #header {
    background-color: #0d8bbb;
    height: fit-content;
    width:100%;
    padding:0
  }

  .title {
    float:left;
    text-align: left;
    margin-left: 10%;
    font-size:25px;
  }

    .menu {
    float:left;

    height: 30px;
    width:100vw;
  }

  
  .version{
    float:right;
    
  }

  .title,.version{
    width:100%;
    color: aliceblue;
    font-family: "Helvetica Neue",Helvetica,"PingFang SC","Hiragino Sans GB","Microsoft YaHei","微软雅黑",Arial,sans-serif;
  }
</style>
