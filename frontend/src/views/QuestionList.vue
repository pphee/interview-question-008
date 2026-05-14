<template>
  <div>
    <div class="bg-[#1a7a3c] text-white px-5 py-3 text-lg font-bold">IT 08-1</div>
    <div class="p-4">
      <button
        class="bg-[#1a7a3c] text-white rounded px-3.5 py-1.5 mb-4 text-sm cursor-pointer border-0 hover:bg-[#155f30]"
        @click="router.push('/add')"
      >
        เพิ่มข้อสอบ
      </button>
      <div v-for="q in questions" :key="q.id" class="border-b border-gray-200 px-4 py-3">
        <div class="flex justify-between items-center mb-2">
          <span>{{ q.number }}. {{ q.question_text }}</span>
          <button
            class="bg-red-600 text-white rounded px-2.5 py-1 text-sm cursor-pointer border-0 hover:bg-red-700"
            @click="handleDelete(q.id)"
          >
            ลบ
          </button>
        </div>
        <div class="flex flex-col pl-5 gap-1.5">
          <label class="flex items-center gap-1.5"><input type="radio" disabled /> {{ q.choice1 }}</label>
          <label class="flex items-center gap-1.5"><input type="radio" disabled /> {{ q.choice2 }}</label>
          <label class="flex items-center gap-1.5"><input type="radio" disabled /> {{ q.choice3 }}</label>
          <label class="flex items-center gap-1.5"><input type="radio" disabled /> {{ q.choice4 }}</label>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getQuestions, deleteQuestion } from '../api/question'

const router = useRouter()
const questions = ref([])

async function loadQuestions() {
  const res = await getQuestions()
  questions.value = res.data
}

async function handleDelete(id) {
  await deleteQuestion(id)
  await loadQuestions()
}

onMounted(loadQuestions)
</script>
