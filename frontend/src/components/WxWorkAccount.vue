<template>
  <div class="wxwork-account-container">
    <h2>企微账号信息</h2>
    <div v-if="loading" class="loading">加载中...</div>
    <div v-else-if="error" class="error-message">{{ error }}</div>
    <div v-else-if="accounts.length > 0" class="accounts-list">
      <div v-for="account in accounts" :key="account.user_id" class="account-card">
        <!-- 头像区域 -->
        <div class="avatar-container">
          <img :src="account.avatar || '/default-avatar.png'" alt="用户头像" class="avatar">
          <span class="status-indicator" :class="account.status === 1 ? 'online' : 'offline'"> </span>
        </div>

        <!-- 信息区域 -->
        <div class="info-container">
          <div class="name-status">
            <h3>{{ account.username || account.name || '未知用户' }}</h3>
            <span class="status-badge" :class="account.status === 1 ? 'online' : 'offline'">
              {{ account.status === 1 ? '在线' : '离线' }}
            </span>
          </div>
          <p class="user-id">用户ID: {{ account.user_id || account.userId || '未知ID' }}</p>
          <!-- <p class="username">用户名: {{ account.username || account.name || '未知用户名' }}</p> -->
        </div>

        <!-- 操作按钮区域 -->
        <div class="action-buttons">
          <button v-if="account.status === 1" class="btn logout-btn" @click="handleLogout(account.user_id)">
            下线
          </button>
          <button v-else class="btn delete-btn" @click="handleDelete(account.user_id)">
            删除
          </button>
        </div>
      </div>
    </div>
    <div v-else class="empty-state">
      <i class="fas fa-user-slash"></i>
      <h3>暂无企微账号</h3>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { LogFrontend, SendWxWorkData } from '../../wailsjs/go/main/App.js'
// 移除旧的日志导入
// import { LogInfo, LogError } from '@/../wailsjs/runtime/runtime.js';

// 接收父组件传递的账号信息
const props = defineProps({
  accountInfo: {
    type: Object,
    default: null
  }
});

// 浏览器环境下的完整Wails运行时模拟 - 提供所有可能用到的API
if (typeof window.runtime === 'undefined') {
  window.runtime = {
    // 日志相关方法
    LogPrint: console.log,
    LogTrace: console.trace,
    LogDebug: console.debug,
    LogInfo: console.info,
    LogWarning: console.warn,
    LogError: console.error,
    LogFatal: console.error,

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

// 状态变量
const loading = ref(false);
const error = ref('');
const accounts = ref([]);

// 计算属性，优先使用父组件传入的数据，如果没有则使用本地数据
const displayAccountInfo = computed(() => {
  const result = props.accountInfo || localAccountInfo.value || null;
  LogFrontend('info', `displayAccountInfo计算结果: ${result ? '有数据' : '无数据'}`);
  if (result) {
    console.log('displayAccountInfo详情:', result);
  }
  return result;
});

// 获取企微账号信息
async function fetchAccountInfo() {
  LogFrontend('info', '开始获取企微账号信息');
  loading.value = true;
  error.value = '';

  try {
    LogFrontend('info', '准备调用GetWxWorkAccountList方法');

    // 通过主程序加载企微账号列表
    if (window.go?.main?.App?.GetWxWorkAccountList) {
      const result = await window.go.main.App.GetWxWorkAccountList();

      // 处理Wails返回的单个值 - 优化处理逻辑
      LogFrontend('info', 'Wails后端返回结果', {
        result,
        resultType: typeof result,
        isArray: Array.isArray(result),
        hasSuccess: result && typeof result === 'object' && result.success !== undefined,
        hasData: result && typeof result === 'object' && result.data !== undefined
      });

      // 处理新的统一对象格式
      if (result && typeof result === 'object') {
        const { success, error: errorMsg, data } = result;

        if (success !== false && Array.isArray(data)) {
          accounts.value = data;
          LogFrontend('info', `成功加载 ${data.length} 个企微账号（对象格式）`);
        } else {
          LogFrontend('warn', errorMsg || '获取数据失败，使用空数组');
          accounts.value = [];
        }
      } else if (Array.isArray(result)) {
        // 兼容旧格式：直接数组
        accounts.value = result;
        LogFrontend('info', `成功加载 ${result.length} 个企微账号（数组格式）`);
      } else {
        LogFrontend('warn', '返回数据格式未知，使用空数组', result);
        accounts.value = [];
      }
    } else {
      LogFrontend('error', 'Wails方法不可用');
      error.value = 'Wails方法不可用';
      accounts.value = [];
    }
  } catch (err) {
    const errorMessage = err?.message || '加载企微账号信息失败';
    LogFrontend('error', `加载过程中出现异常: ${errorMessage}`);
    error.value = errorMessage;
    accounts.value = [];
  } finally {
    loading.value = false;
  }
}

// 处理退出
async function handleLogout(userId) {
  LogFrontend('info', `尝试退出企微账号: ${userId}`);
  try {
    // 找到对应的账号并更新状态
    const account = accounts.value.find(acc => acc.user_id === userId);
    if (account) {
      account.status = 0;
    }
    LogFrontend('info', `账号 ${userId} 已设置为离线状态`);

    const requestData = {
      "type": 11112,
      "data": {}
    };
    const jsonData = JSON.stringify(requestData);

    // 调用后端SendWxWorkData函数，客户端ID暂时使用0
    const result = await SendWxWorkData(userId, jsonData);

  } catch (err) {
    const errorMessage = err && err.message ? err.message : '退出过程中出现异常';
    LogFrontend('error', errorMessage);
  }
}

// 处理删除
async function handleDelete(userId) {
  if (confirm('确定要删除此企微账号吗？')) {
    LogFrontend('info', `删除企微账号: ${userId}`);
    try {
      // 从列表中删除账号
      accounts.value = accounts.value.filter(acc => acc.user_id !== userId);
      LogFrontend('info', `账号 ${userId} 已从列表中删除`);

      // 调用后端方法删除client_status.json中的对应数据
      if (window.go?.main?.App?.DeleteWxWorkAccount) {
        LogFrontend('info', `调用后端删除client_status.json中的账号: ${userId}`);
        const result = await window.go.main.App.DeleteWxWorkAccount(userId);
        LogFrontend('info', `后端删除结果: ${result}`);
      } else {
        LogFrontend('warn', '后端删除方法不可用，仅删除了前端列表中的账号');
      }
    } catch (err) {
      const errorMessage = err && err.message ? err.message : '删除过程中出现异常';
      LogFrontend('error', errorMessage);
    }
  }
}

// 生命周期钩子
onMounted(() => {
  fetchAccountInfo();
});
</script>

<style scoped>
.wxwork-account-container {
  padding: 20px;
}

.loading {
  text-align: center;
  padding: 20px;
  color: #666;
}

.error-message {
  color: #e74c3c;
  padding: 10px;
  background-color: #fadbd8;
  border-radius: 4px;
}

.accounts-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.account-card {
  display: flex;
  align-items: center;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 15px 20px;
  width: 100%;
  box-sizing: border-box;
}

.avatar-container {
  position: relative;
  margin-right: 20px;
  flex-shrink: 0;
}

.avatar {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  object-fit: cover;
  border: 2px solid #f0f0f0;
}

.status-indicator {
  position: absolute;
  bottom: 3px;
  right: 3px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  border: 2px solid white;
}

.status-indicator.online {
  background-color: #2ecc71;
}

.status-indicator.offline {
  background-color: #95a5a6;
}

.info-container {
  flex: 1;
  margin-right: 20px;
}

.name-status {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 5px;
}

h3 {
  font-size: 18px;
  margin: 0;
  color: #333;
}

.status-badge {
  padding: 2px 6px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: bold;
  color: white;
}

.status-badge.online {
  background-color: #2ecc71;
}

.status-badge.offline {
  background-color: #95a5a6;
}

.user-id {
  color: #666;
  margin: 0;
  font-size: 14px;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.btn {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: bold;
  transition: background-color 0.2s;
}

.login-btn {
  background-color: #3498db;
  color: white;
}

.login-btn:hover {
  background-color: #2980b9;
}

.logout-btn {
  background-color: #e74c3c;
  color: white;
}

.logout-btn:hover {
  background-color: #c0392b;
}

.delete-btn {
  background-color: #f39c12;
  color: white;
}

.delete-btn:hover {
  background-color: #d35400;
}

.empty-state {
  text-align: center;
  padding: 40px 0;
  color: #666;
}
</style>