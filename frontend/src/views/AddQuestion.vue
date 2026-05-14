<template>
  <div>
    <div class="bg-[#1a7a3c] text-white px-5 py-3 text-lg font-bold">IT 08-2</div>
    <div class="p-5">
      <div>
        <label class="block mt-2.5 font-bold">คำถาม</label>
        <input
          v-model="form.question_text"
          type="text"
          class="block w-72 my-2 px-2 py-1.5 border border-gray-300 rounded text-sm"
        />
      </div>
      <div>
        <label class="block mt-2.5 font-bold">คำตอบ 1</label>
        <input
          v-model="form.choice1"
          type="text"
          class="block w-72 my-2 px-2 py-1.5 border border-gray-300 rounded text-sm"
        />
      </div>
      <div>
        <label class="block mt-2.5 font-bold">คำตอบ 2</label>
        <input
          v-model="form.choice2"
          type="text"
          class="block w-72 my-2 px-2 py-1.5 border border-gray-300 rounded text-sm"
        />
      </div>
      <div>
        <label class="block mt-2.5 font-bold">คำตอบ 3</label>
        <input
          v-model="form.choice3"
          type="text"
          class="block w-72 my-2 px-2 py-1.5 border border-gray-300 rounded text-sm"
        />
      </div>
      <div>
        <label class="block mt-2.5 font-bold">คำตอบ 4</label>
        <input
          v-model="form.choice4"
          type="text"
          class="block w-72 my-2 px-2 py-1.5 border border-gray-300 rounded text-sm"
        />
      </div>
      <div class="mt-5 flex gap-2.5">
        <button
          class="bg-blue-600 text-white rounded px-4 py-1.5 text-sm cursor-pointer border-0 hover:bg-blue-700"
          @click="handleSave"
        >
          บันทึก
        </button>
        <button
          class="bg-red-600 text-white rounded px-4 py-1.5 text-sm cursor-pointer border-0 hover:bg-red-700"
          @click="router.push('/')"
        >
          ยกเลิก
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import { addQuestion } from '../api/question'

const router = useRouter()
const form = reactive({
  question_text: '',
  choice1: '',
  choice2: '',
  choice3: '',
  choice4: '',
})

async function handleSave() {
  if (!form.question_text || !form.choice1 || !form.choice2 || !form.choice3 || !form.choice4) {
    alert('กรุณากรอกข้อมูลให้ครบถ้วน')
    return
  }
  await addQuestion(form)
  router.push('/')
}
</script>
