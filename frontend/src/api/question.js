import axios from 'axios'

const BASE_URL = '/api/questions'

export const getQuestions = () => axios.get(BASE_URL)
export const addQuestion = (data) => axios.post(BASE_URL, data)
export const deleteQuestion = (id) => axios.delete(`${BASE_URL}/${id}`)
