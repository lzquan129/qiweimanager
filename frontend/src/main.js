// 浏览器环境下的完整Wails运行时模拟 - 在导入Wails库之前执行
if (typeof window.runtime === 'undefined') {
  window.runtime = {
    // 日志相关方法 - 生产环境使用新的LogFrontend接口
    LogPrint: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('info', message);
      } else {
        console.log(message);
      }
    },
    LogTrace: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('debug', message);
      } else {
        console.trace(message);
      }
    },
    LogDebug: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('debug', message);
      } else {
        console.debug(message);
      }
    },
    LogInfo: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('info', message);
      } else {
        console.info(message);
      }
    },
    LogWarning: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('warning', message);
      } else {
        console.warn(message);
      }
    },
    LogError: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('error', message);
      } else {
        console.error(message);
      }
    },
    LogFatal: (message) => {
      if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
        window.go.main.App.LogFrontend('error', 'FATAL: ' + message);
      } else {
        console.error('FATAL: ' + message);
      }
    },

    // 事件相关方法
    EventsOnMultiple: () => console.log('模拟: EventsOnMultiple'),
    EventsOn: () => console.log('模拟: EventsOn'),
    EventsOff: () => console.log('模拟: EventsOff'),
    EventsOnce: () => console.log('模拟: EventsOnce'),
    EventsEmit: () => console.log('模拟: EventsEmit'),

    // 窗口相关方法
    WindowReload: () => console.log('模拟: WindowReload'),
    WindowReloadApp: () => console.log('模拟: WindowReloadApp'),
    WindowSetAlwaysOnTop: () => console.log('模拟: WindowSetAlwaysOnTop'),
    WindowSetSystemDefaultTheme: () => console.log('模拟: WindowSetSystemDefaultTheme'),
    WindowSetLightTheme: () => console.log('模拟: WindowSetLightTheme'),
    WindowSetDarkTheme: () => console.log('模拟: WindowSetDarkTheme'),
    WindowCenter: () => console.log('模拟: WindowCenter'),
    WindowSetTitle: () => console.log('模拟: WindowSetTitle'),
    WindowFullscreen: () => console.log('模拟: WindowFullscreen'),
    WindowUnfullscreen: () => console.log('模拟: WindowUnfullscreen'),
    WindowIsFullscreen: () => false,
    WindowGetSize: () => ({ width: 800, height: 600 }),
    WindowSetSize: () => console.log('模拟: WindowSetSize'),
    WindowSetMaxSize: () => console.log('模拟: WindowSetMaxSize'),
    WindowSetMinSize: () => console.log('模拟: WindowSetMinSize'),
    WindowSetPosition: () => console.log('模拟: WindowSetPosition'),
    WindowGetPosition: () => ({ x: 100, y: 100 }),
    WindowHide: () => console.log('模拟: WindowHide'),
    WindowShow: () => console.log('模拟: WindowShow'),
    WindowMaximise: () => console.log('模拟: WindowMaximise'),
    WindowToggleMaximise: () => console.log('模拟: WindowToggleMaximise'),
    WindowUnmaximise: () => console.log('模拟: WindowUnmaximise'),
    WindowIsMaximised: () => false,
    WindowMinimise: () => console.log('模拟: WindowMinimise'),
    WindowUnminimise: () => console.log('模拟: WindowUnminimise'),
    WindowSetBackgroundColour: () => console.log('模拟: WindowSetBackgroundColour'),
    WindowIsMinimised: () => false,
    WindowIsNormal: () => true,

    // 其他功能方法
    ScreenGetAll: () => [{ id: 1, width: 1920, height: 1080 }],
    BrowserOpenURL: (url) => console.log(`模拟: 打开URL ${url}`),
    Environment: () => ({ os: 'browser' }),
    Quit: () => console.log('模拟: Quit'),
    Hide: () => console.log('模拟: Hide'),
    Show: () => console.log('模拟: Show'),
    ClipboardGetText: () => '',
    ClipboardSetText: (text) => console.log(`模拟: 设置剪贴板文本 ${text}`),
    OnFileDrop: () => console.log('模拟: OnFileDrop'),
    OnFileDropOff: () => console.log('模拟: OnFileDropOff'),
    CanResolveFilePaths: () => false,
    ResolveFilePaths: (files) => files
  };
}

// 添加全局LogFrontend函数
window.LogFrontend = (level, message) => {
  if (typeof window.go !== 'undefined' && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
    return window.go.main.App.LogFrontend(level, message);
  } else {
    console.log(`[前端-${level.toUpperCase()}] ${message}`);
  }
};

// 修改Go函数模拟，添加LogFrontend方法
if (typeof window.go === 'undefined') {
  window.go = {
    main: {
      App: {
        // 模拟GetCallbackConfig函数
        GetCallbackConfig: () => {
          console.log('模拟: 获取回调配置');
          // 返回模拟数据，格式与后端一致 (bool, interface{})
          return [true, {
            callbackUrl: 'http://122.152.234.62:48081/admin-api/crm/work-wx-chat-record-callback/startBotCallback',
            callbackToken: 'd5e9931c1af14ea89150560cd47514a2',
            httpPort: '10001',
            enableCallback: true,
            enableCloudAuth: true
          }];
        },

        // 模拟SaveCallbackConfig函数
        SaveCallbackConfig: (jsonData) => {
          console.log('模拟: 保存回调配置', jsonData);
          // 返回模拟成功结果，格式与后端一致 (bool, string)
          return [true, '配置保存成功'];
        },

        // 模拟SendWxWorkData函数
        SendWxWorkData: (clientId, jsonData) => {
          console.log('模拟: 发送企微数据', clientId, jsonData);
          // 返回模拟成功结果
          return [true, null, null];
        },

        // 模拟GetSystemMemoryUsage函数
        GetSystemMemoryUsage: () => {
          console.log('模拟: 获取系统内存使用情况');
          // 返回模拟内存使用数据
          return [true, Math.floor(Math.random() * 40) + 10]; // 10-50%之间的随机值
        },

        // 模拟LogFrontend函数
        LogFrontend: (level, message) => {
          console.log(`[前端-${level.toUpperCase()}] ${message}`);
        }
      }
    }
  };
}

import { createApp } from 'vue'
import App from './App.vue'
import { LogInfo } from '../wailsjs/runtime/runtime.js'
// 导入Element Plus
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'

// 创建Vue应用实例
const app = createApp(App)

// 使用Element Plus
app.use(ElementPlus)

// 挂载应用到DOM
app.mount('#app')

if (window.go && window.go.main && window.go.main.App && window.go.main.App.LogFrontend) {
  window.go.main.App.LogFrontend('info', 'Vue 3 application successfully mounted');
} else {
  console.log('Vue 3 application successfully mounted');
}
