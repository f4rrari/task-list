<template>
  <div class="page">
    <div class="container">
      <div class="header">
        <h2>任务清单</h2>
        <div>
          <el-button type="primary" @click="goRegister">注册页</el-button>
          <el-button type="danger" @click="logout">退出登录</el-button>
        </div>
      </div>

      <el-card class="add-card">
        <div class="add-form">
          <el-input v-model="form.title" placeholder="任务标题" />
          <el-input v-model="form.description" placeholder="任务描述" />
          <el-select v-model="form.priority" placeholder="优先级" style="width: 120px">
            <el-option label="低" :value="1" />
            <el-option label="中" :value="2" />
            <el-option label="高" :value="3" />
          </el-select>
          <el-button type="primary" @click="handleCreate">新增任务</el-button>
        </div>
      </el-card>

      <el-table :data="tasks" style="width: 100%; margin-top: 20px">
        <el-table-column prop="title" label="标题" min-width="180" />
        <el-table-column prop="description" label="描述" min-width="220" />
        <el-table-column prop="priority" label="优先级" width="100">
          <template #default="scope">
            <el-tag v-if="scope.row.priority === 1">低</el-tag>
            <el-tag v-else-if="scope.row.priority === 2" type="warning">中</el-tag>
            <el-tag v-else type="danger">高</el-tag>
          </template>
        </el-table-column>

        <el-table-column label="完成状态" width="120">
          <template #default="scope">
            <el-switch
              v-model="scope.row.completed"
              @change="handleToggle(scope.row)"
            />
          </template>
        </el-table-column>

        <el-table-column label="操作" width="220">
          <template #default="scope">
            <el-button size="small" @click="openEditDialog(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row.ID)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" title="编辑任务" width="500px">
      <el-form :model="editForm" label-width="80px">
        <el-form-item label="标题">
          <el-input v-model="editForm.title" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="editForm.description" />
        </el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="editForm.priority" style="width: 100%">
            <el-option label="低" :value="1" />
            <el-option label="中" :value="2" />
            <el-option label="高" :value="3" />
          </el-select>
        </el-form-item>
        <el-form-item label="完成">
          <el-switch v-model="editForm.completed" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { ElMessage } from "element-plus";
import { getTasks, createTask, updateTask, deleteTask } from "../api/task";

const router = useRouter();
const tasks = ref([]);
const dialogVisible = ref(false);

const form = reactive({
  title: "",
  description: "",
  priority: 1,
  completed: false,
});

const editForm = reactive({
  ID: null,
  title: "",
  description: "",
  priority: 1,
  completed: false,
});

const loadTasks = async () => {
  try {
    const res = await getTasks();
    tasks.value = res.tasks || [];
  } catch (error) {
    console.error(error);
    ElMessage.error("获取任务失败");
  }
};

const handleCreate = async () => {
  if (!form.title.trim()) {
    ElMessage.warning("请输入任务标题");
    return;
  }

  try {
    await createTask({
      title: form.title,
      description: form.description,
      priority: form.priority,
      completed: false,
    });

    ElMessage.success("创建成功");

    form.title = "";
    form.description = "";
    form.priority = 1;
    form.completed = false;

    loadTasks();
  } catch (error) {
    ElMessage.error(error.response?.data?.error || "创建失败");
  }
};

const handleDelete = async (id) => {
  try {
    await deleteTask(id);
    ElMessage.success("删除成功");
    loadTasks();
  } catch (error) {
    ElMessage.error(error.response?.data?.error || "删除失败");
  }
};

const handleToggle = async (task) => {
  try {
    await updateTask(task.ID, {
      title: task.title,
      description: task.description,
      completed: task.completed,
      priority: task.priority,
    });
    ElMessage.success("状态更新成功");
    loadTasks();
  } catch (error) {
    ElMessage.error(error.response?.data?.error || "状态更新失败");
  }
};

const openEditDialog = (task) => {
  editForm.ID = task.ID;
  editForm.title = task.title;
  editForm.description = task.description;
  editForm.priority = task.priority;
  editForm.completed = task.completed;
  dialogVisible.value = true;
};

const handleUpdate = async () => {
  try {
    await updateTask(editForm.ID, {
      title: editForm.title,
      description: editForm.description,
      completed: editForm.completed,
      priority: editForm.priority,
    });

    ElMessage.success("更新成功");
    dialogVisible.value = false;
    loadTasks();
  } catch (error) {
    ElMessage.error(error.response?.data?.error || "更新失败");
  }
};

const logout = () => {
  localStorage.removeItem("token");
  router.push("/login");
};

const goRegister = () => {
  router.push("/register");
};

onMounted(() => {
  loadTasks();
});
</script>

<style scoped>
.page {
  min-height: 100vh;
  background: #f5f7fa;
  padding: 32px;
}

.container {
  max-width: 1100px;
  margin: 0 auto;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.add-card {
  margin-bottom: 20px;
}

.add-form {
  display: flex;
  gap: 12px;
  align-items: center;
}
</style>