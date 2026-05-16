<template>
  <div class="operation-logs-container">
    <div class="logs-header">
      <h2>操作记录</h2>
    </div>

    <div class="logs-table-container">
      <!-- 操作记录表格 -->
      <el-table v-loading="isLoading" :data="sortedLogs" class="logs-table" border>
        <el-table-column prop="time" label="时间" width="80" />
        <el-table-column prop="source" label="来源" width="100" />
        <el-table-column prop="type" label="类型" width="60">
          <template #default="scope">
            <span :class="{
              'text-info': scope.row.type === 'info',
              'text-warning': scope.row.type === 'warning',
              'text-danger': scope.row.type === 'error'
            }">
              {{ scope.row.type }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="content" label="内容" min-width="260" />
        <el-table-column prop="duration" label="耗时(ms)" width="100" align="right" />
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue';
import { DebugLoadLogEntries, LogFrontend } from '../../wailsjs/go/main/App.js';

// 响应式数据
const logs = ref([]);
const isLoading = ref(false);

// 计算属性：按时间倒序排序的日志
const sortedLogs = computed(() => {
  return [...logs.value].sort((a, b) => b.id - a.id).slice(0, 10);
});

// 加载操作日志数据
async function loadOperationLogs() {
  isLoading.value = true;
  try {
    LogFrontend('info', '开始加载操作日志数据...');

    const result = await DebugLoadLogEntries();
    LogFrontend('info', '操作日志加载完成', result);

    if (result.success) {
      // 只取最新的10条数据
      logs.value = result.entries || [];
      LogFrontend('info', `成功加载 ${logs.value.length} 条操作日志`);
    } else {
      LogFrontend('error', '加载操作日志失败:', result.error);
      logs.value = [];
    }
  } catch (error) {
    LogFrontend('error', '加载操作日志时发生错误:', error.message);
    logs.value = [];
  } finally {
    isLoading.value = false;
  }
}

// 生命周期钩子
onMounted(() => {
  LogFrontend('info', '操作日志组件挂载，开始加载数据');
  loadOperationLogs();
});
</script>

<style scoped>
.operation-logs-container {
  width: 100%;
  padding: 10px 10px;
  box-sizing: border-box;
}

.logs-header {
  margin-bottom: 20px;
  text-align: center;
}

.logs-header h2 {
  margin: 0;
  color: #333;
  font-size: 24px;
  font-weight: 600;
}

.logs-table-container {
  overflow-x: auto;
  border: 1px solid #eee;
  border-radius: 2px;
  background-color: #fff;
  box-shadow: 0 2px 3px 0 rgba(0, 0, 0, 0.1);
}

.logs-table {
  width: 100%;
  border-collapse: collapse;
}

.logs-table :deep(.el-table__header-wrapper) th {
  background-color: #f5f7fa;
  font-weight: 600;
  color: #333;
  font-size: 14px;
}

.logs-table :deep(.el-table__body-wrapper) td {
  font-size: 13px;
  padding: 8px 1px;
}

.logs-table :deep(.el-table__body-wrapper) tr:hover {
  background-color: #f5f7fa;
}

.text-info {
  color: #409eff;
  font-weight: 500;
}

.text-warning {
  color: #e6a23c;
  font-weight: 500;
}

.text-danger {
  color: #f56c6c;
  font-weight: 500;
}

.empty-logs {
  padding: 40px 0;
  text-align: center;
  color: #999;
  font-size: 14px;
}
</style>