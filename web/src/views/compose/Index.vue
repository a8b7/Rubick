<template>
  <div class="page-container">
    <Card class="shadow-xl">
      <CardContent class="p-6">
        <div class="mb-4 flex items-center justify-between">
          <CardTitle>Compose 项目</CardTitle>
          <Button @click="$router.push('/compose/create')">新建项目</Button>
        </div>

        <div v-if="loading" class="flex justify-center py-8">
          <Spinner class="size-6" />
        </div>
        <Table v-else>
          <TableHeader>
            <TableRow>
              <TableHead>项目名称</TableHead>
              <TableHead>主机</TableHead>
              <TableHead>状态</TableHead>
              <TableHead>创建时间</TableHead>
              <TableHead>操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="project in projects" :key="project.id">
              <TableCell>{{ project.name }}</TableCell>
              <TableCell>{{ project.host?.name || '-' }}</TableCell>
              <TableCell>
                <Badge
                  :class="project.status === 'running'
                    ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-600'
                    : 'border-blue-500/20 bg-blue-500/10 text-blue-600'"
                >
                  {{ project.status }}
                </Badge>
              </TableCell>
              <TableCell>{{ new Date(project.created_at).toLocaleString() }}</TableCell>
              <TableCell>
                <div class="flex gap-2">
                  <Button
                    size="sm"
                    :disabled="project.status === 'running'"
                    @click="composeUp(project)"
                  >启动</Button>
                  <Button
                    variant="destructive"
                    size="sm"
                    :disabled="project.status !== 'running'"
                    @click="composeDown(project)"
                  >停止</Button>
                  <Button
                    variant="outline"
                    size="sm"
                    @click="$router.push(`/compose/${project.id}`)"
                  >详情</Button>
                  <Button
                    variant="outline"
                    size="sm"
                    @click="$router.push(`/compose/${project.id}/edit`)"
                  >编辑</Button>
                  <Button
                    variant="destructive"
                    size="sm"
                    @click="deleteProject(project)"
                  >删除</Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <Confirm ref="confirmRef" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { composeApi, type ComposeProject } from '@/api'
import { showToast } from '@/utils/toast'
import Confirm from '@/components/Confirm.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardTitle } from '@/components/ui/card'
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table'
import { Badge } from '@/components/ui/badge'
import { Spinner } from '@/components/ui/spinner'

const projects = ref<ComposeProject[]>([])
const loading = ref(false)
const confirmRef = ref<InstanceType<typeof Confirm> | null>(null)

async function loadProjects() {
  loading.value = true
  try {
    const res = await composeApi.list()
    projects.value = res.data.data
  } finally {
    loading.value = false
  }
}

async function composeUp(project: ComposeProject) {
  try {
    await composeApi.up(project.id, { detach: true })
    showToast('项目已启动', 'success')
    loadProjects()
  } catch {}
}

async function composeDown(project: ComposeProject) {
  try {
    await composeApi.down(project.id)
    showToast('项目已停止', 'success')
    loadProjects()
  } catch {}
}

async function deleteProject(project: ComposeProject) {
  const result = await confirmRef.value?.confirm({
    title: '删除确认',
    message: `确定删除项目 "${project.name}"?`,
    type: 'danger'
  })
  if (result && result.confirmed) {
    await composeApi.delete(project.id)
    showToast('项目已删除', 'success')
    loadProjects()
  }
}

onMounted(loadProjects)
</script>
