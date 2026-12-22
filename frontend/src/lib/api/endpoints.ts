import { getJson, postJson, putJson, delJson } from "./client";

export const me = {
  profile: () => getJson<any>("/api/me/profile"),
  updateProfile: (body: any) => putJson("/api/me/profile/update", body),
  exams: (q = "") => getJson<any[]>("/api/me/exam" + q),
  exam: (id: string) => getJson<any>("/api/me/exam/" + id),
  submit: (id: string, body: any) =>
    postJson("/api/me/exam/" + id + "/submit", body),
  result: (id: string) => getJson<any>("/api/me/exam/" + id + "/result"),
};

export const teacher = {
  exams: (q = "") => getJson<any[]>("/api/teacher/exam" + q),
  createExam: (subjectId: string, body: any) =>
    postJson("/api/exam/" + subjectId + "/add", body),
  exam: (id: string) => getJson<any>("/api/exam/" + id),
  updateExam: (id: string, body: any) =>
    putJson("/api/exam/" + id + "/update", body),
  deleteExam: (id: string) => delJson("/api/exam/" + id + "/delete"),
  results: (id: string) => getJson<any>("/api/exam/" + id + "/results"),
  questions: (examId: string, q = "") =>
    getJson<any[]>("/api/exam/" + examId + "/examquestion" + q),
  createQuestion: (examId: string, body: any) =>
    postJson("/api/exam/" + examId + "/examquestion/add", body),
  updateQuestion: (examId: string, id: string, body: any) =>
    putJson("/api/exam/" + examId + "/examquestion/" + id + "/update", body),
  deleteQuestion: (examId: string, id: string) =>
    delJson("/api/exam/" + examId + "/examquestion/" + id + "/delete"),
};

function crud(base: string) {
  return {
    list: (q = "") => getJson<any[]>(base + q),
    show: (id: string) => getJson<any>(base + "/" + id),
    create: (body: any) => postJson(base + "/add", body),
    update: (id: string, body: any) =>
      putJson(base + "/" + id + "/update", body),
    remove: (id: string) => delJson(base + "/" + id + "/delete"),
  };
}

export const admin = {
  users: crud("/api/user"),
  roles: crud("/api/role"),
  majors: crud("/api/major"),
  levels: crud("/api/level"),
  classes: crud("/api/class"),
  subjects: crud("/api/subject"),
  teachers: crud("/api/teacher"),
  students: crud("/api/student"),
  exams: {
    ...crud("/api/exam"),
    list: (q = "") => getJson<any[]>("/api/exam" + q),
    exam: (id: string) => getJson<any>("/api/exam/" + id),
    questions: (id: string) => getJson<any[]>("/api/exam/" + id + "/examquestion"),
    results: (id: string) => getJson<any>("/api/exam/" + id + "/results"),
  },
};
