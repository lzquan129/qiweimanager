<template>
  <div id="app">
    <!-- 登录框 -->
    <LoginModal :is-visible="!isLoggedIn" @login-success="handleLoginSuccess" @login-failed="handleLoginFailed" />

    <div v-if="isLoggedIn" class="layout-container">
      <!-- 左侧菜单 -->
      <nav class="side-nav">
        <!-- 左侧顶栏 -->
        <div class="side-nav-header">
          <h1>酱道<span class="pro">SmartBot</span></h1>
        </div>

        <!-- 菜单项 -->
        <ul>
          <li :class="{ 'active': activeSection === '系统设置' }"><a href="#" @click="navigate('系统设置')">系统首页</a></li>
          <li :class="{ 'active': activeSection === '企微账号' }"><a href="#" @click="navigate('企微账号')">企微账号</a></li>
          <li :class="{ 'active': activeSection === '操作记录' }"><a href="#" @click="navigate('操作记录')">操作记录</a></li>
          <li :class="{ 'active': activeSection === '回调配置' }"><a href="#" @click="navigate('回调配置')">回调配置</a></li>
        </ul>

        <!-- 底部运行天数和版本信息 -->
        <div class="side-nav-footer">
          <div class="status" style="text-align: left; font-size: 14px;">运行天数: <span
              style="font-size: 16px; font-weight: bold;">{{ runningDays }}</span> 天</div>
          <div class="version" style="text-align: left; font-size: 12px; color: #666;">版本号: <span>{{ appVersion
          }}</span></div>
          <button @click="logout"
            style="margin-top: 10px; padding: 5px 10px; font-size: 12px; background: #ff4d4f; color: white; border: none; border-radius: 3px; cursor: pointer;">
            退出登录
          </button>
        </div>
      </nav>

      <!-- 主内容区域 -->
      <div class="main-content">
        <main>
          <!-- 动态内容区域 -->
          <div v-if="activeSection === '系统设置'" class="system-settings-content">
            <div class="cards">
              <div class="card">
                <div class="card-icon">🌍</div>
                <div class="card-title">消息累计</div>
                <div class="card-value">0</div>
              </div>
              <div class="card">
                <div class="card-icon">📁</div>
                <div class="card-title">系统占用</div>
                <div class="card-value">{{ memoryUsage }}%</div>
                <div class="card-progress">
                  <div class="progress-bar">
                    <div class="progress-fill" :style="{ width: memoryUsage + '%' }"></div>
                  </div>
                </div>
              </div>
              <div class="card">
                <div class="card-icon">💻</div>
                <div class="card-title">活跃账号</div>
                <div class="card-value">{{ activeClientCount }}</div>
              </div>
              <div class="card">
                <div class="card-icon">🚀</div>
                <div class="card-title">新的开始</div>
                <button id="startWxworkBtn" class="card-btn" @click="handleStartWxwork">启动企微</button>
              </div>
            </div>
          </div>

          <!-- 企微账号内容区域 -->
          <div v-else-if="activeSection === '企微账号'" class="wxwork-account-content">
            <WxWorkAccount :account-info="wxWorkAccountInfo" />
          </div>

          <!-- 操作记录内容区域 -->
          <div v-else-if="activeSection === '操作记录'" class="operation-logs-content">
            <OperationLogs />
          </div>

          <!-- 回调配置内容区域 -->
          <div v-else-if="activeSection === '回调配置'" class="callback-config-content">
            <h2>回调配置</h2>
            <div class="config-form">
              <div class="form-group">
                <label>Http回调地址</label>
                <textarea v-model="callbackUrl" placeholder="请输入回调地址" rows="3"></textarea>
              </div>

              <div class="form-group">
                <label>文件上传地址</label>
                <textarea v-model="fileUploadUrl" placeholder="请输入文件上传地址" rows="3"></textarea>
              </div>

              <!--  <div class="form-group">
                <label>回调Token配置</label>
                <input v-model="callbackToken" type="text" placeholder="请输入回调Token">
              </div> -->

              <div class="form-group">
                <label>http端口</label>
                <input v-model="httpPort" type="text" placeholder="请输入http端口">
              </div>

              <div class="form-group">
                <label>设备编码</label>
                <input v-model="deviceCode" type="text" placeholder="请输入设备编码">
              </div>

              <div class="form-group">
                <label>开启回调</label>
                <label class="switch">
                  <input type="checkbox" v-model="enableCallback">
                  <span class="slider round"></span>
                </label>
                <span class="status-text">{{ enableCallback ? '已开启' : '已关闭' }}</span>
              </div>

              <div class="form-group">
                <label>授权云管理端</label>
                <label class="switch">
                  <input type="checkbox" v-model="enableCloudAuth">
                  <span class="slider round"></span>
                </label>
                <span class="status-text">{{ enableCloudAuth ? '已开启' : '已关闭' }}</span>
              </div>

              <div class="form-actions">
                <button class="save-btn" @click="handleSaveConfig">保存设置</button>
              </div>
            </div>
          </div>
        </main>
      </div>
    </div>



    <!-- 状态通知 -->
    <div v-if="showNotification" class="notification {{ notificationType }}">
      {{ notificationMessage }}
    </div>
  </div>
</template>

<style scoped>
.notification {
  position: absolute;
  left: 220px;
  color: red;
  padding: 10px 15px;
  background-color: rgba(255, 255, 255, 0.9);
  border-radius: 4px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
  z-index: 1000;
}
</style>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue';
import { GetSystemMemoryUsage, SendWxWorkData, GetCallbackConfig, SaveCallbackConfig, GetActiveClientCount, LogFrontend } from '../wailsjs/go/main/App.js';
// 导入组件
import WxWorkAccount from '@/components/WxWorkAccount.vue';
import OperationLogs from '@/components/OperationLogs.vue';
import LoginModal from '@/components/LoginModal.vue';

// 状态变量
const showNotification = ref(false);
const notificationMessage = ref('');
const notificationType = ref('success');
const runningDays = ref(1);
const activeSection = ref('系统设置');
const memoryUsage = ref(0);
const appVersion = ref('2.1.3'); // 应用版本号
const wxWorkAccountInfo = ref(null);
const activeClientCount = ref(0); // 活跃账号数量
const isLoggedIn = ref(false); // 登录状态

// 回调配置相关状态
const callbackUrl = ref('');
const callbackToken = ref('');
const httpPort = ref('');
const enableCallback = ref(true);
const enableCloudAuth = ref(true);
const fileUploadUrl = ref('http://122.152.234.62:48081/admin-api/infra/file/upload');
const deviceCode = ref('');

// 定时器ID
let activeClientCountInterval = null;

// 退出登录
function logout() {
  isLoggedIn.value = false;
  localStorage.removeItem('isLoggedIn');
  localStorage.removeItem('rememberedUsername');
  localStorage.removeItem('rememberedPassword');
  LogFrontend('info', '用户已退出登录');
}

// 导航处理
async function navigate(section) {
  LogFrontend('debug', `导航到: ${section}`);
  activeSection.value = section;

  // 企微账号信息现在从本地JSON文件加载
  if (section === '企微账号') {
    LogFrontend('info', '进入企微账号页面，信息将从本地配置文件加载');
    // 这里不需要主动加载，因为WxWorkAccount组件会通过onMounted自动加载
  }
}

// 保存回调配置
async function handleSaveConfig() {
  LogFrontend('info', '保存回调配置');

  try {
    // 构建配置数据
    const configData = {
      callbackUrl: callbackUrl.value,
      callbackToken: callbackToken.value,
      httpPort: httpPort.value,
      enableCallback: enableCallback.value,
      enableCloudAuth: enableCloudAuth.value,
      fileUploadUrl: fileUploadUrl.value,
      deviceCode: deviceCode.value
    };

    // 调用后端API保存配置
    LogFrontend('debug', `配置数据: ${JSON.stringify(configData)}`);
    const jsonData = JSON.stringify(configData);

    // 在Wails中，Go函数的多返回值会被转换为JavaScript数组
    // SaveCallbackConfig在后端返回的是(bool, string)
    let success = false;
    let message = '';

    try {
      const result = await SaveCallbackConfig(jsonData);

      // 处理可能的返回值格式
      if (Array.isArray(result)) {
        [success, message] = result;
      } else if (result === true) {
        success = true;
      } else if (typeof result === 'string') {
        message = result;
      }
    } catch (err) {
      message = err.message || '未知错误';
    }

    if (success) {
      // 显示保存成功通知
      showNotificationMessage('配置保存成功，请重启应用', 'success');
    } else {
      // 显示保存失败通知
      //showNotificationMessage('保存配置失败: ' + message, 'error');
    }
  } catch (error) {
    LogFrontend('error', `保存配置失败: ${error}`);
    //showNotificationMessage('保存配置失败: ' + error.message, 'error');
  }
}

// 从exe路径加载配置
async function loadConfigFromExePath() {
  console.log('[信息] [前端] 尝试从exe同级目录config文件夹加载config.json');

  try {
    // 调用Go函数获取配置
    const configFromExe = await window.go.main.App.GetCallbackConfig();

    console.log('[调试] [前端] GetCallbackConfig原始返回:', configFromExe);

    // 现在直接接收配置对象，不再处理元组
    if (configFromExe && typeof configFromExe === 'object') {
      console.log('[信息] [前端] 从exe路径成功加载配置:', configFromExe);
      return configFromExe;
    } else {
      console.warn('[警告] [前端] 从exe路径加载配置失败，返回格式不正确:', configFromExe);
      return null;
    }
  } catch (error) {
    console.error('[错误] [前端] 从exe路径加载配置时出错:', error);
    return null;
  }
}

// 加载回调配置（优先从exe路径加载）
async function loadCallbackConfig() {
  try {
    LogFrontend('info', '加载回调配置');

    // 尝试从exe路径加载配置
    const configFromExe = await loadConfigFromExePath();

    if (configFromExe) {
      // 使用从exe路径加载的配置
      // 正确处理嵌套结构
      const callbackConfig = configFromExe.callbackConfig || configFromExe.CallbackConfig || configFromExe;

      callbackUrl.value = callbackConfig.callbackUrl || callbackConfig.CallbackURL || 'http://122.152.234.62:48081/admin-api/crm/work-wx-chat-record-callback/startBotCallback';
      callbackToken.value = callbackConfig.callbackToken || callbackConfig.CallbackToken || 'd5e9931c1af14ea89150560cd47514a2';
      httpPort.value = callbackConfig.httpPort || callbackConfig.HTTPPort || '10001';
      enableCallback.value = callbackConfig.enableCallback !== undefined ? callbackConfig.enableCallback :
        (callbackConfig.EnableCallback !== undefined ? callbackConfig.EnableCallback : true);
      enableCloudAuth.value = callbackConfig.enableCloudAuth !== undefined ? callbackConfig.enableCloudAuth :
        (callbackConfig.EnableCloudAuth !== undefined ? callbackConfig.EnableCloudAuth : true);
      fileUploadUrl.value = callbackConfig.fileUploadUrl || callbackConfig.FileUploadUrl || 'http://122.152.234.62:48081/admin-api/infra/file/upload';
      deviceCode.value = callbackConfig.deviceCode || callbackConfig.DeviceCode || '';
      LogFrontend('info', `成功从exe路径加载回调配置: ${JSON.stringify({
        callbackUrl: callbackUrl.value,
        callbackToken: callbackToken.value,
        httpPort: httpPort.value,
        enableCallback: enableCallback.value,
        enableCloudAuth: enableCloudAuth.value,
        fileUploadUrl: fileUploadUrl.value
      })}`);
    } else {
      // 使用默认值
      callbackUrl.value = 'http://122.152.234.62:48081/admin-api/crm/work-wx-chat-record-callback/startBotCallback';
      callbackToken.value = 'd5e9931c1af14ea89150560cd47514a2';
      httpPort.value = '10001';
      enableCallback.value = true;
      enableCloudAuth.value = true;
      fileUploadUrl.value = 'http://122.152.234.62:48081/admin-api/infra/file/upload';
      deviceCode.value = '';
      LogFrontend('info', '使用默认回调配置');
    }
  } catch (error) {
    LogFrontend('error', `加载回调配置时出现异常: ${error}`);
    // 异常时使用默认值
    callbackUrl.value = 'http://122.152.234.62:48081/admin-api/crm/work-wx-chat-record-callback/startBotCallback';
    callbackToken.value = 'd5e9931c1af14ea89150560cd47514a2';
    httpPort.value = '10001';
    enableCallback.value = true;
    enableCloudAuth.value = true;
    fileUploadUrl.value = 'http://122.152.234.62:48081/admin-api/infra/file/upload';
    deviceCode.value = '';
    LogFrontend('info', '异常时使用默认回调配置');
  }
}

// 启动企微按钮处理
async function handleStartWxwork() {
  LogFrontend('info', '启动企微按钮点击，正在发送启动请求...');

  try {
    // 启动企微进程
    const requestData = {
      "type": 10000,
      "data": {}
    };
    const jsonData = JSON.stringify(requestData);

    // 调用后端SendWxWorkData函数，客户端ID暂时使用0
    const result = await SendWxWorkData("0", jsonData);

    // 处理可能的返回值格式
    let success = false;
    let error = null;

    if (Array.isArray(result)) {
      // 数组格式: [success, error]
      if (result.length >= 2) {
        [success, error] = result;
      } else if (result.length === 1) {
        success = result[0];
      }
    } else if (result && typeof result === 'object') {
      // 对象格式: {success, error}
      success = result.success;
      error = result.error;
    } else {
      // 未知格式
      LogFrontend('warn', `SendWxWorkData返回未知格式: ${JSON.stringify(result)}`);
      success = Boolean(result);
    }

    if (error) {
      LogFrontend('error', `发送启动企微请求失败: ${error}`);
      //showNotificationMessage('启动企微失败: ' + error, 'error');
      return;
    }

    if (success) {
      LogFrontend('info', '启动企微请求发送成功');
      //showNotificationMessage('已发送启动企微请求', 'success');
    } else {
      LogFrontend('error', '启动企微请求返回失败');
      //showNotificationMessage('启动企微失败，请重试', 'error');
    }
  } catch (err) {
    LogFrontend('error', `启动企微过程中出现异常: ${err}`);
    //showNotificationMessage('启动企微时出现异常: ' + err.message, 'error');
  }
}

// 计算运行天数（从1开始）
function calculateRunningDays() {
  // 假设应用启动时间存储在localStorage中
  let startTime = localStorage.getItem('appStartTime');

  // 如果没有启动时间，设置为当前时间
  if (!startTime) {
    startTime = new Date().toISOString();
    localStorage.setItem('appStartTime', startTime);
  }

  // 计算从启动时间到现在的天数差（从1开始）
  const startDate = new Date(startTime);
  const currentDate = new Date();
  const timeDiff = currentDate - startDate;
  const daysDiff = Math.floor(timeDiff / (1000 * 3600 * 24)) + 1; // 从1开始计算

  return daysDiff;
}

// 显示通知
function showNotificationMessage(message, type = 'success', duration = 3000) {
  notificationMessage.value = message;
  notificationType.value = type;
  showNotification.value = true;

  setTimeout(() => {
    showNotification.value = false;
  }, duration);
}

// 登录处理方法
const handleLoginSuccess = (loginData) => {
  isLoggedIn.value = true;
  localStorage.setItem('isLoggedIn', 'true');
  LogFrontend('info', `用户登录成功: ${loginData.username}`);
  showNotificationMessage('登录成功，欢迎使用酱道SmartBot！', 'success');

  // 登录成功后初始化应用数据
  runningDays.value = calculateRunningDays();
  updateMemoryUsage();
  loadCallbackConfig();
  updateActiveClientCount();

  // 设置定时器
  setInterval(() => {
    runningDays.value = calculateRunningDays();
  }, 900000);

  setInterval(() => {
    updateMemoryUsage();
  }, 9000);

  activeClientCountInterval = setInterval(updateActiveClientCount, 900000);
};

const handleLoginFailed = (error) => {
  LogFrontend('error', `用户登录失败: ${error}`);
  //showNotificationMessage('登录失败: ' + error, 'error');
};



// 获取系统内存使用情况（区分开发和生产环境）
async function updateMemoryUsage() {
  // 检测是否在Wails环境中运行（生产环境）
  const isWailsEnvironment = typeof window !== 'undefined' && window['go'] && window['go']['main'];

  if (isWailsEnvironment) {
    try {
      // 在Wails环境中，调用Go后端获取真实内存使用情况
      const usage = await GetSystemMemoryUsage();
      // 保留一位小数
      memoryUsage.value = Math.round(usage * 10) / 10;
    } catch (error) {
      LogFrontend('error', `获取系统内存信息失败: ${error}`);
      // 只在开发环境显示错误通知，避免生产环境干扰用户
      if (import.meta.env.DEV) {
        //showNotificationMessage('无法获取真实内存信息，使用模拟数据', 'error');
      }
      // 出错时使用模拟数据作为备选
      useEnhancedMockMemoryData();
    }
  } else {
    // 在纯浏览器环境中（开发环境），直接使用模拟数据
    LogFrontend('debug', '在开发环境中，使用模拟数据');
    useEnhancedMockMemoryData();
  }
}

// 增强的模拟数据算法（更接近真实系统内存波动）
function useEnhancedMockMemoryData() {
  const baseUsage = 45; // 基础使用率
  const trendAmplitude = 15; // 趋势波动幅度
  const noiseAmplitude = 5; // 随机波动幅度
  const timeFactor = Date.now() / 60000; // 每分钟变化的时间因子

  // 生成有规律的趋势变化（结合正弦曲线创造周期性）
  const trend = Math.sin(timeFactor * 0.2) * trendAmplitude;

  // 生成随机噪声
  const noise = (Math.random() * noiseAmplitude * 2) - noiseAmplitude;

  // 计算最终内存使用率
  let calculatedUsage = baseUsage + trend + noise;

  // 确保值在合理范围内
  calculatedUsage = Math.max(20, Math.min(90, calculatedUsage));

  // 保留一位小数
  memoryUsage.value = Math.round(calculatedUsage * 10) / 10;
}



// 获取活跃客户端数量
async function updateActiveClientCount() {
  try {
    // 检测是否在Wails环境中运行
    const isWailsEnvironment = typeof window !== 'undefined' && window['go'] && window['go']['main'];

    if (isWailsEnvironment) {
      try {
        // 在Wails环境中，调用Go后端获取活跃客户端数量
        const count = await GetActiveClientCount();
        activeClientCount.value = count;
        LogFrontend('debug', `获取活跃客户端数量: ${count}`);
      } catch (error) {
        LogFrontend('error', `获取活跃客户端数量失败: ${error}`);
        //showNotificationMessage('获取活跃客户端数量失败:', error);
        // 出错时使用0作为默认值
        activeClientCount.value = 0;
      }
    } else {
      // 在开发环境中，使用模拟数据
      LogFrontend('debug', '在开发环境中，使用模拟活跃客户端数量');
      activeClientCount.value = 3; // 开发环境模拟3个活跃客户端
    }
  } catch (error) {
    LogFrontend('error', `更新活跃客户端数量时出错: ${error}`);
    activeClientCount.value = 0;
  }
}

// 生命周期钩子
onMounted(async () => {
  // 每次启动时清空appStartTime
  localStorage.removeItem('appStartTime');

  // 检查是否已登录 - 默认未登录状态
  const savedLogin = localStorage.getItem('isLoggedIn');
  isLoggedIn.value = savedLogin === 'false'; //登录开关

  // 开发环境：强制显示登录框
  if (import.meta.env.DEV || !savedLogin) {
    isLoggedIn.value = false;
    localStorage.removeItem('isLoggedIn');
    console.log('强制显示登录框 - 已清除登录状态');
  }

  LogFrontend('info', 'StarBot Pro frontend loaded successfully');
  LogFrontend('info', `当前登录状态: ${isLoggedIn.value ? '已登录' : '未登录'}`);

  // 如果已登录，才初始化应用数据
  if (isLoggedIn.value) {
    // 初始化运行天数
    runningDays.value = calculateRunningDays();

    // 初始化内存使用
    updateMemoryUsage();

    // 加载回调配置
    loadCallbackConfig();

    // 获取初始活跃客户端数量
    await updateActiveClientCount();

    // 每90秒更新一次运行天数
    setInterval(() => {
      runningDays.value = calculateRunningDays();
    }, 90000);

    // 每9秒更新一次内存使用情况
    setInterval(() => {
      updateMemoryUsage();
    }, 9000);

    // 每8秒（15分钟）更新一次活跃客户端数量
    activeClientCountInterval = setInterval(updateActiveClientCount, 8000);
  }
});

onUnmounted(() => {
  // 清理工作
  if (activeClientCountInterval) {
    clearInterval(activeClientCountInterval);
  }
});
</script>

<style>
@import './style.css';
@import './app.css';



/* 通知样式 */
.notification {
  position: fixed;
  bottom: 20px;
  right: 20px;
  padding: 10px;
  border-radius: 4px;
  color: red;
  z-index: 1000;
}

.notification.success {
  background-color: #2ecc71;
}

.notification.error {
  background-color: #e74c3c;
}

/* 回调配置表单样式 */
.config-form {
  width: 100%;
  max-width: 600px;
}

.form-group {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
  width: 100%;
}

.form-group label {
  width: 150px;
  font-size: 14px;
  color: #333;
  text-align: left;
}

.form-group input[type="text"] {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  box-sizing: border-box;
  max-width: 400px;
}

/* Http回调地址输入框样式 */
.config-form .form-group textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  line-height: 24px;
  resize: vertical;
  min-height: 90px;
  font-family: inherit;
}

/* 开关样式 */
.switch {
  position: relative;
  display: inline-block;
  width: 40px;
  height: 20px;
  margin: 0 10px;
}

.switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: #ccc;
  transition: .4s;
  border-radius: 20px;
}

.slider:before {
  position: absolute;
  content: "";
  height: 16px;
  width: 16px;
  left: 2px;
  bottom: 2px;
  background-color: white;
  transition: .4s;
  border-radius: 50%;
}

input:checked+.slider {
  background-color: #4CAF50;
}

input:checked+.slider:before {
  transform: translateX(20px);
}

.status-text {
  color: #4CAF50;
  font-size: 14px;
}

.form-actions {
  margin-top: 30px;
  display: flex;
  justify-content: flex-start;
}

.save-btn {
  padding: 10px 24px;
  background-color: #4CAF50;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.save-btn:hover {
  background-color: #45a049;
}
</style>