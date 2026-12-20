package routes

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Zyprush18/Scorely/database"
	"github.com/Zyprush18/Scorely/handlers/auth"
	"github.com/Zyprush18/Scorely/handlers/class"
	"github.com/Zyprush18/Scorely/handlers/exam"
	"github.com/Zyprush18/Scorely/handlers/examquestion"
	"github.com/Zyprush18/Scorely/handlers/level"
	"github.com/Zyprush18/Scorely/handlers/major"
	"github.com/Zyprush18/Scorely/handlers/role"
	"github.com/Zyprush18/Scorely/handlers/student"
	studentexamhandler "github.com/Zyprush18/Scorely/handlers/studentexam"
	"github.com/Zyprush18/Scorely/handlers/subject"
	"github.com/Zyprush18/Scorely/handlers/teacher"
	"github.com/Zyprush18/Scorely/handlers/user"
	"github.com/Zyprush18/Scorely/helper"
	"github.com/Zyprush18/Scorely/middleware"
	"github.com/Zyprush18/Scorely/repository/repoauth"
	"github.com/Zyprush18/Scorely/repository/repoclass"
	"github.com/Zyprush18/Scorely/repository/repoexamquestions"
	"github.com/Zyprush18/Scorely/repository/repoexams"
	"github.com/Zyprush18/Scorely/repository/repolevel"
	"github.com/Zyprush18/Scorely/repository/repomajor"
	"github.com/Zyprush18/Scorely/repository/reporole"
	"github.com/Zyprush18/Scorely/repository/repostudent"
	"github.com/Zyprush18/Scorely/repository/repostudentexam"
	"github.com/Zyprush18/Scorely/repository/reposubject"
	"github.com/Zyprush18/Scorely/repository/repoteacher"
	"github.com/Zyprush18/Scorely/repository/repouser"
	"github.com/Zyprush18/Scorely/service/classservice"
	"github.com/Zyprush18/Scorely/service/majorservice"
	"github.com/Zyprush18/Scorely/service/serviceauth"
	"github.com/Zyprush18/Scorely/service/serviceexam"
	"github.com/Zyprush18/Scorely/service/serviceexamquest"
	"github.com/Zyprush18/Scorely/service/servicelevel"
	"github.com/Zyprush18/Scorely/service/servicerole"
	"github.com/Zyprush18/Scorely/service/servicestudent"
	"github.com/Zyprush18/Scorely/service/serviceteacher"
	"github.com/Zyprush18/Scorely/service/studentexam"
	"github.com/Zyprush18/Scorely/service/subjectservice"
	"github.com/Zyprush18/Scorely/service/userservice"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/Zyprush18/Scorely/docs"
)

func RunApp(redisClient *redis.Client) {
	pathlog := "./log/app.log"
	initlog := helper.NewLogger(pathlog)
	// connect database
	initDb, err := database.Connect()
	if err != nil {
		initlog.Logfile(err.Error())
		log.Fatalln("Connection Refused")
	}

	adminMux := http.NewServeMux()
	// daftar role
	adm := "admin"
	tch := "teacher"
	sdn := "student"

	// login
	authrepo := repoauth.ConnectDb(initDb)
	authservice := serviceauth.ConnectRepo(redisClient, authrepo)
	handlerauth := auth.ConnectService(authservice, initlog)

	// route login
	adminMux.HandleFunc("/api/login", handlerauth.Login)

	// route register
	adminMux.HandleFunc("/api/register", handlerauth.Signup)

	// route logout
	adminMux.Handle("/api/logout", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerauth.Logout), adm, tch, sdn))

	// role
	roleRepo := reporole.RolesMysql(initDb)
	roleService := servicerole.NewRoleService(roleRepo)
	roleHandler := role.RoleHandler(roleService, initlog)

	// role route
	adminMux.Handle("/api/role", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(roleHandler.GetRole), adm))
	adminMux.Handle("/api/role/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(roleHandler.AddRoles), adm))
	adminMux.Handle("/api/role/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(roleHandler.Show), adm))
	adminMux.Handle("/api/role/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(roleHandler.Update), adm))
	adminMux.Handle("/api/role/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(roleHandler.Delete), adm))

	// user
	userRepo := repouser.NewUserDatabase(initDb)
	userService := userservice.NewUserService(userRepo)
	userhandler := user.NewHandlerUser(userService, initlog)

	// user route
	adminMux.Handle("/api/user", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(userhandler.GetAllUser), adm))
	adminMux.Handle("/api/user/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(userhandler.Create), adm))
	adminMux.Handle("/api/user/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(userhandler.Show), adm))
	adminMux.Handle("/api/user/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(userhandler.Update), adm))
	adminMux.Handle("/api/user/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(userhandler.Delete), adm))

	// major
	majorrepo := repomajor.ConnectDb(initDb)
	majorservice := majorservice.RepoMajorConn(majorrepo)
	hanldermajor := major.Handlers(majorservice, initlog)

	// major route
	adminMux.Handle("/api/major", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(hanldermajor.GetAllData), adm))
	adminMux.Handle("/api/major/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(hanldermajor.Create), adm))
	adminMux.Handle("/api/major/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(hanldermajor.Show), adm))
	adminMux.Handle("/api/major/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(hanldermajor.Updated), adm))
	adminMux.Handle("/api/major/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(hanldermajor.Deleted), adm))

	// level
	levelrepo := repolevel.ConnectDb(initDb)
	levelservice := servicelevel.ConnectRepo(levelrepo)
	handlerlevel := level.ConnectService(levelservice, initlog)

	// route level
	adminMux.Handle("/api/level", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerlevel.GetAll), adm))
	adminMux.Handle("/api/level/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerlevel.Create), adm))
	adminMux.Handle("/api/level/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerlevel.Show), adm))
	adminMux.Handle("/api/level/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerlevel.Update), adm))
	adminMux.Handle("/api/level/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerlevel.Delete), adm))

	// class
	classrepo := repoclass.ConnectDb(initDb)
	serviceclass := classservice.NewClassService(classrepo)
	handlerclass := class.NewHandlerClass(serviceclass, initlog)

	// route class
	adminMux.Handle("/api/class", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerclass.GetAll), adm))
	adminMux.Handle("/api/class/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerclass.Create), adm))
	adminMux.Handle("/api/class/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerclass.Show), adm))
	adminMux.Handle("/api/class/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerclass.Update), adm))
	adminMux.Handle("/api/class/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerclass.Delete), adm))

	// student
	studentrepo := repostudent.ConnectDb(initDb)
	servicestudent := servicestudent.NewServiceStudent(studentrepo)
	handlerstudent := student.NewHandlerStudent(servicestudent, initlog)

	// route student (admin)
	adminMux.Handle("/api/student", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.GetAll), adm))
	adminMux.Handle("/api/student/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.Create), adm))
	adminMux.Handle("/api/student/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.Show), adm))
	adminMux.Handle("/api/student/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.Update), adm))
	adminMux.Handle("/api/student/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.Delete), adm))

	// route student profile (self)
	adminMux.Handle("/api/me/profile", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.Profile), sdn))
	adminMux.Handle("/api/me/profile/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerstudent.UpdateProfile), sdn))

	// teacher
	teacherrepo := repoteacher.ConnectDb(initDb)
	servicesteacher := serviceteacher.ConnectRepo(teacherrepo, initDb)
	handlerteacher := teacher.ConnectService(servicesteacher, initlog)

	// route teacher
	adminMux.Handle("/api/teacher", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerteacher.GetAll), adm))
	adminMux.Handle("/api/teacher/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerteacher.Create), adm))
	adminMux.Handle("/api/teacher/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerteacher.Show), adm))
	adminMux.Handle("/api/teacher/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerteacher.Update), adm))
	adminMux.Handle("/api/teacher/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerteacher.Delete), adm))

	// subject
	subjectrepo := reposubject.ConnectDb(initDb)
	servicesubjects := subjectservice.ConnectRepo(subjectrepo)
	subjecthandler := subject.ConnectService(servicesubjects, initlog)

	// route subject
	adminMux.Handle("/api/subject", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(subjecthandler.GetAll), adm))
	adminMux.Handle("/api/subject/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(subjecthandler.Create), adm))
	adminMux.Handle("/api/subject/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(subjecthandler.Show), adm))
	adminMux.Handle("/api/subject/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(subjecthandler.Update), adm))
	adminMux.Handle("/api/subject/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(subjecthandler.Delete), adm))

	// exams
	examrepo := repoexams.ConnectDb(initDb)
	examservice := serviceexam.ConnectRepo(examrepo)
	handlerexam := exam.ConnServc(examservice, initlog)

	// route exam
	adminMux.Handle("/api/exam", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexam.GetALl), adm))
	adminMux.Handle("/api/teacher/exam", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexam.FindByIdTeacher), tch))
	adminMux.Handle("/api/exam/{subject_id}/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexam.Create), adm, tch))
	adminMux.Handle("/api/exam/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexam.Show), adm, tch))
	adminMux.Handle("/api/exam/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexam.Update), adm, tch))
	adminMux.Handle("/api/exam/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexam.Delete), adm, tch))

	// exam question
	examquestrepo := repoexamquestions.ConnectDB(initDb)
	examquestservice := serviceexamquest.ConnectRepo(examquestrepo)
	handlerexamquest := examquestion.ConnectService(examquestservice, initlog)

	// route exam question
	adminMux.Handle("/api/exam/{id_exam}/examquestion", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexamquest.GetAll), adm, tch))
	adminMux.Handle("/api/exam/{id_exam}/examquestion/add", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexamquest.Create), adm, tch))
	adminMux.Handle("/api/exam/{id_exam}/examquestion/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexamquest.Show), adm, tch))
	adminMux.Handle("/api/exam/{id_exam}/examquestion/{id}/update", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexamquest.Update), adm, tch))
	adminMux.Handle("/api/exam/{id_exam}/examquestion/{id}/delete", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerexamquest.Delete), adm, tch))

	// student exam
	studentExamRepo := repostudentexam.ConnectDb(initDb)
	studentExamService := studentexam.ConnectRepo(studentExamRepo, examrepo)
	handlerStudentExam := studentexamhandler.ConnectService(studentExamService, initlog)

	adminMux.Handle("/api/me/exam", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerStudentExam.GetAll), sdn))
	adminMux.Handle("/api/me/exam/{id}", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerStudentExam.Show), sdn))
	adminMux.Handle("/api/me/exam/{id}/submit", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerStudentExam.Submit), sdn))
	adminMux.Handle("/api/me/exam/{id}/result", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerStudentExam.Result), sdn))
	adminMux.Handle("/api/exam/{id}/results", middleware.MiddlewareAuth(redisClient, http.HandlerFunc(handlerStudentExam.ExamResults), adm, tch))

	adminMux.Handle("/swagger/", httpSwagger.WrapHandler)

	fmt.Println("🚀 running on: http://localhost:8000")
	srv := &http.Server{
		Addr:              ":8000",
		Handler:           middleware.Security(middleware.Recover(adminMux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			initlog.Logfile(err.Error())
			log.Fatalln(err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		initlog.Logfile(err.Error())
	}
}
