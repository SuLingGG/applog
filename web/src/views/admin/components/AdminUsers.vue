<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import {
  createUser,
  getUsers,
  updateUser,
  type AdminUser
} from "@/api/admin";
import { useUserStoreHook } from "@/store/modules/user";
import { formatTimestamp } from "@/utils/time";

const loading = ref(false);
const rows = ref<AdminUser[]>([]);
const currentUser = computed(() => useUserStoreHook().username);

const createVisible = ref(false);
const createSaving = ref(false);
const createForm = reactive({ username: "", password: "", role: "viewer" as "admin" | "viewer" });

const editVisible = ref(false);
const editSaving = ref(false);
const editTarget = ref<AdminUser | null>(null);
const editForm = reactive({ role: "viewer" as "admin" | "viewer", disabled: false, password: "" });

async function load() {
  loading.value = true;
  try {
    rows.value = (await getUsers())?.rows ?? [];
  } catch {
    ElMessage.error("加载用户失败");
    rows.value = [];
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  createForm.username = "";
  createForm.password = "";
  createForm.role = "viewer";
  createVisible.value = true;
}

async function submitCreate() {
  if (!createForm.username.trim() || createForm.password.length < 6) {
    ElMessage.warning("用户名不能为空，密码至少 6 位");
    return;
  }
  createSaving.value = true;
  try {
    await createUser({
      username: createForm.username.trim(),
      password: createForm.password,
      role: createForm.role
    });
    ElMessage.success("用户已创建");
    createVisible.value = false;
    await load();
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "创建用户失败");
  } finally {
    createSaving.value = false;
  }
}

function openEdit(row: AdminUser) {
  editTarget.value = row;
  editForm.role = row.role === "admin" ? "admin" : "viewer";
  editForm.disabled = row.disabled;
  editForm.password = "";
  editVisible.value = true;
}

async function submitEdit() {
  if (!editTarget.value) return;
  editSaving.value = true;
  try {
    await updateUser(editTarget.value.username, {
      role: editForm.role,
      disabled: editForm.disabled,
      ...(editForm.password ? { password: editForm.password } : {})
    });
    ElMessage.success("用户已更新");
    editVisible.value = false;
    await load();
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : "更新用户失败");
  } finally {
    editSaving.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="users">
    <div class="toolbar">
      <div class="hint">admin 可管理用户；viewer 只能查询与导出。最后一个管理员不能被降级或禁用。</div>
      <el-button type="primary" @click="openCreate">新建用户</el-button>
    </div>

    <el-card shadow="never" class="table-card">
      <div class="table-fill">
        <vxe-table
          :data="rows"
          :loading="loading"
          height="100%"
          size="medium"
          show-overflow
          empty-text="暂无用户"
        >
          <vxe-column field="username" title="用户名" min-width="160" />
          <vxe-column field="role" title="角色" width="110">
            <template #default="{ row }">
              <el-tag :type="row.role === 'admin' ? 'warning' : 'info'" size="small">
                {{ row.role }}
              </el-tag>
            </template>
          </vxe-column>
          <vxe-column field="disabled" title="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.disabled ? 'danger' : 'success'" size="small">
                {{ row.disabled ? "已禁用" : "正常" }}
              </el-tag>
            </template>
          </vxe-column>
          <vxe-column field="created_at" title="创建时间" width="190">
            <template #default="{ row }">{{ formatTimestamp(row.created_at) }}</template>
          </vxe-column>
          <vxe-column field="updated_at" title="更新时间" width="190">
            <template #default="{ row }">{{ formatTimestamp(row.updated_at) }}</template>
          </vxe-column>
          <vxe-column title="操作" width="100" fixed="right" align="center">
            <template #default="{ row }">
              <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            </template>
          </vxe-column>
        </vxe-table>
      </div>
    </el-card>

    <el-dialog v-model="createVisible" title="新建用户" width="420px">
      <el-form label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="createForm.username" autocomplete="off" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="createForm.password" type="password" show-password autocomplete="new-password" />
        </el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="createForm.role">
            <el-radio value="viewer">viewer</el-radio>
            <el-radio value="admin">admin</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="createSaving" @click="submitCreate">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="editVisible" title="编辑用户" width="420px">
      <el-form label-width="80px">
        <el-form-item label="用户名">
          <el-input :model-value="editTarget?.username" disabled />
        </el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="editForm.role">
            <el-radio value="viewer">viewer</el-radio>
            <el-radio value="admin">admin</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="禁用">
          <el-switch v-model="editForm.disabled" :disabled="editTarget?.username === currentUser" />
          <span v-if="editTarget?.username === currentUser" class="self-tip">不能禁用当前账号</span>
        </el-form-item>
        <el-form-item label="重置密码">
          <el-input
            v-model="editForm.password"
            type="password"
            show-password
            placeholder="留空则不修改"
            autocomplete="new-password"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" :loading="editSaving" @click="submitEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.users { display: flex; flex-direction: column; gap: 12px; height: calc(100vh - 230px); min-height: 360px; }
.toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.hint { color: var(--app-muted); font-size: 12px; }
.self-tip { margin-left: 8px; color: var(--app-muted); font-size: 12px; }
</style>
