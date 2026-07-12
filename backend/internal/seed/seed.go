// Package seed — демо-данные: 3 демо-аккаунта, шаблоны roadmap по странам,
// задачи в разных статусах, вложения, учётные данные вузов, чаты, встречи.
// Выполняется один раз: если в users уже есть записи — пропускается.
package seed

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"

	"teenteched/backend/internal/storage"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type seeder struct {
	ctx  context.Context
	pool *pgxpool.Pool
	key  string // CRED_SECRET для pgp_sym_encrypt
	err  error
}

func (s *seeder) exec(sql string, args ...any) {
	if s.err != nil {
		return
	}
	_, s.err = s.pool.Exec(s.ctx, sql, args...)
	if s.err != nil {
		s.err = fmt.Errorf("%w\nSQL: %.120s", s.err, sql)
	}
}

func (s *seeder) row(dest *string, sql string, args ...any) {
	if s.err != nil {
		return
	}
	s.err = s.pool.QueryRow(s.ctx, sql, args...).Scan(dest)
	if s.err != nil {
		s.err = fmt.Errorf("%w\nSQL: %.120s", s.err, sql)
	}
}

func hash(pw string) string {
	b, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b)
}

func day(offset int) time.Time {
	return time.Now().AddDate(0, 0, offset)
}

// Run засевает БД, если она пуста.
func Run(ctx context.Context, pool *pgxpool.Pool, credSecret string, store storage.Storage) error {
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	log.Println("сид: заполняю демо-данные…")
	s := &seeder{ctx: ctx, pool: pool, key: credSecret}

	// ---------- Пользователи ----------
	newUser := func(email, pw, role, first, last, phone, color string) string {
		var id string
		s.row(&id, `INSERT INTO users (email, password_hash, role, first_name, last_name, phone, avatar_color)
			VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`, email, hash(pw), role, first, last, phone, color)
		return id
	}
	superAdmin := newUser("admin@teenteched.test", "Admin1234!", "super_admin", "Дария", "Ахметова", "+7 701 111 22 33", "#FFD400")
	admin2 := newUser("marat.admin@teenteched.test", "Admin1234!", "admin", "Марат", "Оспанов", "+7 702 222 33 44", "#8BD46A")
	mentor := newUser("mentor@teenteched.test", "Mentor1234!", "mentor", "Алия", "Каримова", "+7 705 333 44 55", "#FFB347")
	mentor2 := newUser("erlan.mentor@teenteched.test", "Mentor1234!", "mentor", "Ерлан", "Сапаров", "+7 707 444 55 66", "#7A5CFF")
	mentor3 := newUser("jamila.mentor@teenteched.test", "Mentor1234!", "mentor", "Джамиля", "Нуртас", "+7 708 555 66 77", "#4AD2C0")
	tina := newUser("applicant@teenteched.test", "Applicant1234!", "applicant", "Тина", "Алиева", "+7 747 100 20 30", "#FFD400")
	symbat := newUser("symbat@teenteched.test", "Student1234!", "applicant", "Сымбат", "Ержанова", "+7 747 200 30 40", "#FF6B9D")
	kairat := newUser("kairat@teenteched.test", "Student1234!", "applicant", "Кайрат", "Бекжанов", "+7 747 300 40 50", "#4AD2C0")
	aigerim := newUser("aigerim@teenteched.test", "Student1234!", "applicant", "Айгерим", "Токтарова", "+7 747 400 50 60", "#7A5CFF")
	dias := newUser("dias@teenteched.test", "Student1234!", "applicant", "Диас", "Мухамедов", "+7 747 500 60 70", "#8BD46A")
	alisher := newUser("alisher@teenteched.test", "Student1234!", "applicant", "Алишер", "Сулейменов", "+7 747 600 70 80", "#FFB347")

	// Назначения менторов: у Алии (демо-ментора) — 3 студента
	assign := func(m, a string) {
		s.exec(`INSERT INTO mentor_assignments (mentor_id, applicant_id, assigned_by) VALUES ($1,$2,$3)`, m, a, superAdmin)
	}
	assign(mentor, tina)
	assign(mentor, symbat)
	assign(mentor, kairat)
	assign(mentor2, aigerim)
	assign(mentor2, dias)
	assign(mentor3, alisher)

	// ---------- Страны и университеты ----------
	newCountry := func(code, name, emoji string) string {
		var id string
		s.row(&id, `INSERT INTO countries (code, name, flag_emoji, flag_url)
			VALUES ($1,$2,$3,$4) RETURNING id::text`,
			code, name, emoji, "https://flagcdn.com/w320/"+code+".png")
		return id
	}
	cn := newCountry("cn", "Китай", "🇨🇳")
	de := newCountry("de", "Германия", "🇩🇪")
	kr := newCountry("kr", "Южная Корея", "🇰🇷")
	us := newCountry("us", "США", "🇺🇸")
	gb := newCountry("gb", "Великобритания", "🇬🇧")
	my := newCountry("my", "Малайзия", "🇲🇾")
	_ = us
	_ = gb
	_ = my

	newUni := func(country, name, city, desc, site string, rank int, tuition string, grants bool) string {
		var id string
		s.row(&id, `INSERT INTO universities (country_id, name, city, description, website, world_ranking, tuition_range, has_grants)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`, country, name, city, desc, site, rank, tuition, grants)
		return id
	}
	tsinghua := newUni(cn, "Tsinghua University", "Пекин", "Ведущий технический вуз Китая, сильные инженерные и CS-программы.", "https://www.tsinghua.edu.cn", 12, "$4 000–6 000/год", true)
	newUni(cn, "Peking University", "Пекин", "Топ-университет Китая по естественным и гуманитарным наукам.", "https://www.pku.edu.cn", 14, "$4 000–6 000/год", true)
	newUni(cn, "Shanghai Jiao Tong University", "Шанхай", "Инженерия, медицина, бизнес; активные программы для иностранцев.", "https://www.sjtu.edu.cn", 45, "$3 500–5 500/год", true)
	newUni(cn, "Zhejiang University", "Ханчжоу", "Один из крупнейших исследовательских вузов, щедрые стипендии CSC.", "https://www.zju.edu.cn", 44, "$3 000–5 000/год", true)
	newUni(de, "Technical University of Munich", "Мюнхен", "Ведущий технический вуз Германии; обучение почти бесплатное.", "https://www.tum.de", 28, "€0–3 000/год", true)
	newUni(de, "RWTH Aachen University", "Ахен", "Крупнейший технический университет Германии.", "https://www.rwth-aachen.de", 90, "€0–1 000/год", false)
	newUni(de, "Heidelberg University", "Гейдельберг", "Старейший университет Германии, сильные науки о жизни.", "https://www.uni-heidelberg.de", 84, "€0–1 500/год", true)
	newUni(kr, "Seoul National University", "Сеул", "Флагманский университет Кореи.", "https://www.snu.ac.kr", 31, "$2 500–6 000/год", true)
	newUni(kr, "KAIST", "Тэджон", "Ведущий научно-технический вуз, полные стипендии для иностранцев.", "https://www.kaist.ac.kr", 53, "полная стипендия", true)
	newUni(kr, "Yonsei University", "Сеул", "Частный топ-вуз, программы Global Leaders.", "https://www.yonsei.ac.kr", 76, "$5 000–9 000/год", true)

	// ---------- Roadmap-шаблоны ----------
	newTemplate := func(name, country, degree string, year int, desc string) string {
		var id string
		s.row(&id, `INSERT INTO roadmap_templates (name, country_id, degree, year, description, created_by)
			VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, name, country, degree, year, desc, superAdmin)
		return id
	}
	newTplStage := func(tpl, name, desc string, pos int) string {
		var id string
		s.row(&id, `INSERT INTO template_stages (template_id, name, description, position)
			VALUES ($1,$2,$3,$4) RETURNING id`, tpl, name, desc, pos)
		return id
	}
	newTplTask := func(stage, title, desc, priority, audience string, dueOffset, pos int) {
		s.exec(`INSERT INTO template_tasks (stage_id, title, description, priority, audience, due_offset_days, position)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`, stage, title, desc, priority, audience, dueOffset, pos)
	}

	// Китай · Бакалавриат · 2026
	tplCN := newTemplate("Китай · Бакалавриат", cn, "bachelors", 2026, "Полный путь поступления в вузы Китая: от онбординга до отъезда, включая грант CSC.")
	st1 := newTplStage(tplCN, "Онбординг", "Знакомство, цели, договор", 1)
	newTplTask(st1, "Знакомство с ментором", "Первый созвон: цели, ожидания, план работы", "required", "applicant", 3, 1)
	newTplTask(st1, "Заполнение профиля и целей", "Анкета студента: успеваемость, интересы, бюджет", "required", "applicant", 5, 2)
	newTplTask(st1, "Профориентационные тесты", "Тесты на профориентацию и уровень языка", "required", "applicant", 10, 3)
	newTplTask(st1, "Подготовить договор сопровождения", "Договор и приложение с программой", "required", "coordinator", 4, 4)
	st2 := newTplStage(tplCN, "Pre-Admission", "Документы и шорт-лист", 2)
	newTplTask(st2, "Шорт-лист вузов и специальностей", "5–8 вузов с шансами и стоимостью", "required", "applicant", 20, 1)
	newTplTask(st2, "Мотивационное эссе", "Personal statement под требования вузов", "required", "applicant", 30, 2)
	newTplTask(st2, "CV / резюме", "Академическое резюме на английском", "recommended", "applicant", 35, 3)
	newTplTask(st2, "Рекомендательные письма", "2 письма от преподавателей", "required", "applicant", 40, 4)
	newTplTask(st2, "Перевод и нотариат документов", "Аттестат/транскрипт на английский или китайский", "required", "applicant", 45, 5)
	newTplTask(st2, "Проверить пакет документов", "Комплектность и требования каждого вуза", "required", "coordinator", 48, 6)
	st3 := newTplStage(tplCN, "Admission", "Подача и гранты", 3)
	newTplTask(st3, "Заполнение анкет вузов", "Совместное заполнение онлайн-заявок", "required", "applicant", 60, 1)
	newTplTask(st3, "Заявка на грант CSC", "Китайский правительственный грант", "required", "applicant", 65, 2)
	newTplTask(st3, "Оплата application fee", "Сборы вузов ($30–150)", "required", "applicant", 70, 3)
	newTplTask(st3, "Подготовка к интервью", "Мок-интервью с ментором", "recommended", "applicant", 80, 4)
	newTplTask(st3, "Запросить invoice у вуза", "Счёт на оплату для визы", "required", "coordinator", 85, 5)
	st4 := newTplStage(tplCN, "Post-Admission", "Виза и подготовка к отъезду", 4)
	newTplTask(st4, "Получить admission letter и JW202", "Оригиналы документов от вуза", "required", "applicant", 100, 1)
	newTplTask(st4, "Студенческая виза X1", "Подача в визовый центр", "required", "applicant", 110, 2)
	newTplTask(st4, "Бронирование общежития", "Заявка на кампус или квартиру", "recommended", "applicant", 115, 3)
	newTplTask(st4, "Билеты и страховка", "Перелёт и медицинская страховка", "recommended", "applicant", 120, 4)
	st5 := newTplStage(tplCN, "Off-boarding", "Прибытие и завершение", 5)
	newTplTask(st5, "Прибытие и регистрация в вузе", "Заселение, регистрация, полиция", "required", "applicant", 130, 1)
	newTplTask(st5, "Success story", "Отзыв и кейс для TeenTechEd", "optional", "applicant", 140, 2)

	// Германия · Бакалавриат · 2026
	tplDE := newTemplate("Германия · Бакалавриат", de, "bachelors", 2026, "Поступление в немецкие вузы: uni-assist, APS, Studienkolleg при необходимости.")
	d1 := newTplStage(tplDE, "Онбординг", "Цели и стратегия", 1)
	newTplTask(d1, "Знакомство с ментором", "Стартовый созвон", "required", "applicant", 3, 1)
	newTplTask(d1, "Оценка шансов и выбор пути", "Прямое поступление или Studienkolleg", "required", "applicant", 7, 2)
	d2 := newTplStage(tplDE, "Pre-Admission", "Языки и документы", 2)
	newTplTask(d2, "Сертификат немецкого/английского", "TestDaF / IELTS по программе", "required", "applicant", 30, 1)
	newTplTask(d2, "APS-сертификат", "Проверка документов APS", "required", "applicant", 40, 2)
	newTplTask(d2, "Мотивационное письмо", "Motivationsschreiben", "recommended", "applicant", 45, 3)
	d3 := newTplStage(tplDE, "Admission", "uni-assist и подача", 3)
	newTplTask(d3, "Заявка через uni-assist", "Подача в выбранные вузы", "required", "applicant", 60, 1)
	newTplTask(d3, "Проверить статусы заявок", "Отслеживание портала", "required", "coordinator", 70, 2)
	d4 := newTplStage(tplDE, "Post-Admission", "Виза и блокированный счёт", 4)
	newTplTask(d4, "Блокированный счёт (Sperrkonto)", "€11 904 на год", "required", "applicant", 90, 1)
	newTplTask(d4, "Национальная виза D", "Запись в посольство", "required", "applicant", 100, 2)
	d5 := newTplStage(tplDE, "Off-boarding", "Переезд", 5)
	newTplTask(d5, "Anmeldung и заселение", "Регистрация по месту жительства", "required", "applicant", 120, 1)

	// Южная Корея · Магистратура · 2026
	tplKR := newTemplate("Южная Корея · Магистратура", kr, "masters", 2026, "Магистратура в Корее: контакт с профессором, GKS и вузовские стипендии.")
	k1 := newTplStage(tplKR, "Онбординг", "Цели и профиль", 1)
	newTplTask(k1, "Знакомство с ментором", "Стартовый созвон", "required", "applicant", 3, 1)
	newTplTask(k1, "Research interests", "Определение направления исследований", "required", "applicant", 10, 2)
	k2 := newTplStage(tplKR, "Pre-Admission", "Профессор и документы", 2)
	newTplTask(k2, "Письмо профессору", "Cold e-mail с CV и research proposal", "required", "applicant", 25, 1)
	newTplTask(k2, "TOPIK / IELTS", "Языковой сертификат", "required", "applicant", 40, 2)
	newTplTask(k2, "Research proposal", "План исследования 2–3 стр.", "required", "applicant", 45, 3)
	k3 := newTplStage(tplKR, "Admission", "GKS и подача", 3)
	newTplTask(k3, "Заявка GKS", "Правительственная стипендия Кореи", "required", "applicant", 60, 1)
	newTplTask(k3, "Подача в вузы", "2–3 университета", "required", "applicant", 70, 2)
	k4 := newTplStage(tplKR, "Post-Admission", "Виза", 4)
	newTplTask(k4, "Виза D-2", "Стандартная студенческая виза", "required", "applicant", 100, 1)
	k5 := newTplStage(tplKR, "Off-boarding", "Переезд", 5)
	newTplTask(k5, "Прибытие и ARC", "Регистрация иностранца", "required", "applicant", 130, 1)

	// ---------- Roadmap Тины (демо-студент): Китай · Bachelors · 2026 ----------
	var rmTina string
	s.row(&rmTina, `INSERT INTO roadmaps (applicant_id, mentor_id, template_id, name, country_id, degree, year)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		tina, mentor, tplCN, "Китай · Бакалавриат", cn, "bachelors", 2026)

	newStage := func(rm, name, desc string, pos int, status string) string {
		var id string
		s.row(&id, `INSERT INTO stages (roadmap_id, name, description, position, status)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`, rm, name, desc, pos, status)
		return id
	}
	newTask := func(stage, rm, title, desc, assignee, priority, audience, status string, due time.Time, pos int) string {
		var id string
		s.row(&id, `INSERT INTO tasks (stage_id, roadmap_id, title, description, assignee_id, created_by, priority, audience, status, due_date, position)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`,
			stage, rm, title, desc, assignee, mentor, priority, audience, status, due, pos)
		return id
	}
	newSubtask := func(task, title string, done bool, pos int) {
		s.exec(`INSERT INTO subtasks (task_id, title, is_done, position) VALUES ($1,$2,$3,$4)`, task, title, done, pos)
	}

	ts1 := newStage(rmTina, "Онбординг", "Знакомство, цели, договор", 1, "done")
	newTask(ts1, rmTina, "Знакомство с ментором", "Первый созвон: цели, ожидания, план работы", tina, "required", "applicant", "done", day(-40), 1)
	newTask(ts1, rmTina, "Заполнение профиля и целей", "Анкета студента: успеваемость, интересы, бюджет", tina, "required", "applicant", "done", day(-35), 2)
	newTask(ts1, rmTina, "Профориентационные тесты", "Тесты на профориентацию и уровень языка", tina, "required", "applicant", "done", day(-30), 3)
	newTask(ts1, rmTina, "Подготовить договор сопровождения", "Договор подписан обеими сторонами", superAdmin, "required", "coordinator", "done", day(-38), 4)

	ts2 := newStage(rmTina, "Pre-Admission", "Документы и шорт-лист", 2, "in_progress")
	newTask(ts2, rmTina, "Шорт-лист вузов и специальностей", "Согласован: Tsinghua, PKU, SJTU, ZJU + 2 запасных", tina, "required", "applicant", "done", day(-10), 1)
	essay := newTask(ts2, rmTina, "Мотивационное эссе", "Personal statement: черновик v2 на проверке у ментора", tina, "required", "applicant", "in_progress", day(5), 2)
	newSubtask(essay, "Черновик v1", true, 1)
	newSubtask(essay, "Правки ментора (круг 1)", true, 2)
	newSubtask(essay, "Усилить вступление конкретным примером", false, 3)
	newSubtask(essay, "Финальная вычитка", false, 4)
	cv := newTask(ts2, rmTina, "CV / резюме", "Академический формат на английском", tina, "recommended", "applicant", "in_progress", day(8), 3)
	newSubtask(cv, "Собрать достижения и олимпиады", true, 1)
	newSubtask(cv, "Оформить по шаблону TeenTechEd", false, 2)
	newTask(ts2, rmTina, "Рекомендательные письма", "2 письма от преподавателей математики и физики", tina, "required", "applicant", "planned", day(14), 4)
	newTask(ts2, rmTina, "Перевод и нотариат документов", "Аттестат и транскрипт — перевод на английский", tina, "required", "applicant", "planned", day(20), 5)
	newTask(ts2, rmTina, "Проверить пакет документов", "Сверка комплектности по чек-листам вузов", mentor, "required", "coordinator", "in_progress", day(22), 6)

	ts3 := newStage(rmTina, "Admission", "Подача и гранты", 3, "planned")
	newTask(ts3, rmTina, "Заполнение анкет вузов", "Совместное заполнение онлайн-заявок", tina, "required", "applicant", "planned", day(35), 1)
	newTask(ts3, rmTina, "Заявка на грант CSC", "Китайский правительственный грант", tina, "required", "applicant", "planned", day(40), 2)
	newTask(ts3, rmTina, "Оплата application fee", "Tsinghua $75, PKU $60, SJTU $50", tina, "required", "applicant", "planned", day(45), 3)
	newTask(ts3, rmTina, "Подготовка к интервью", "Мок-интервью с ментором", tina, "recommended", "applicant", "planned", day(55), 4)
	newTask(ts3, rmTina, "Запросить invoice у вуза", "Счёт на оплату для визы", mentor, "required", "coordinator", "planned", day(60), 5)

	ts4 := newStage(rmTina, "Post-Admission", "Виза и подготовка к отъезду", 4, "planned")
	newTask(ts4, rmTina, "Получить admission letter и JW202", "Оригиналы документов от вуза", tina, "required", "applicant", "planned", day(75), 1)
	newTask(ts4, rmTina, "Студенческая виза X1", "Подача в визовый центр", tina, "required", "applicant", "planned", day(85), 2)
	newTask(ts4, rmTina, "Бронирование общежития", "Заявка на кампус", tina, "recommended", "applicant", "planned", day(90), 3)

	ts5 := newStage(rmTina, "Off-boarding", "Прибытие и завершение", 5, "planned")
	newTask(ts5, rmTina, "Прибытие и регистрация в вузе", "Заселение и регистрация", tina, "required", "applicant", "planned", day(120), 1)
	newTask(ts5, rmTina, "Success story", "Отзыв и кейс для TeenTechEd", tina, "optional", "applicant", "planned", day(130), 2)

	// ---------- Roadmap Сымбат (Германия) и Кайрата (Китай) — студенты Алии ----------
	var rmSymbat string
	s.row(&rmSymbat, `INSERT INTO roadmaps (applicant_id, mentor_id, template_id, name, country_id, degree, year)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		symbat, mentor, tplDE, "Германия · Бакалавриат", de, "bachelors", 2026)
	ss1 := newStage(rmSymbat, "Онбординг", "Цели и стратегия", 1, "done")
	newTask(ss1, rmSymbat, "Знакомство с ментором", "Стартовый созвон", symbat, "required", "applicant", "done", day(-20), 1)
	newTask(ss1, rmSymbat, "Оценка шансов и выбор пути", "Выбран путь: Studienkolleg", symbat, "required", "applicant", "done", day(-15), 2)
	ss2 := newStage(rmSymbat, "Pre-Admission", "Языки и документы", 2, "in_progress")
	newTask(ss2, rmSymbat, "Сертификат немецкого", "TestDaF — подготовка к экзамену", symbat, "required", "applicant", "in_progress", day(12), 1)
	newTask(ss2, rmSymbat, "APS-сертификат", "Сбор документов для APS", symbat, "required", "applicant", "planned", day(25), 2)

	var rmKairat string
	s.row(&rmKairat, `INSERT INTO roadmaps (applicant_id, mentor_id, template_id, name, country_id, degree, year)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		kairat, mentor, tplCN, "Китай · Бакалавриат", cn, "bachelors", 2026)
	ks1 := newStage(rmKairat, "Онбординг", "Знакомство, цели, договор", 1, "done")
	newTask(ks1, rmKairat, "Знакомство с ментором", "Стартовый созвон", kairat, "required", "applicant", "done", day(-25), 1)
	ks2 := newStage(rmKairat, "Pre-Admission", "Документы и шорт-лист", 2, "in_progress")
	newTask(ks2, rmKairat, "Шорт-лист вузов", "ZJU, SJTU и запасные варианты", kairat, "required", "applicant", "in_progress", day(6), 1)
	newTask(ks2, rmKairat, "Мотивационное эссе", "Черновик v1", kairat, "required", "applicant", "planned", day(15), 2)

	// Roadmap Айгерим (Корея, ментор Ерлан) — для админской картины
	var rmAigerim string
	s.row(&rmAigerim, `INSERT INTO roadmaps (applicant_id, mentor_id, template_id, name, country_id, degree, year)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		aigerim, mentor2, tplKR, "Южная Корея · Магистратура", kr, "masters", 2026)
	as1 := newStage(rmAigerim, "Онбординг", "Цели и профиль", 1, "in_progress")
	newTask(as1, rmAigerim, "Знакомство с ментором", "Стартовый созвон", aigerim, "required", "applicant", "in_progress", day(2), 1)

	// ---------- Вложения Тины ----------
	putFile := func(key, content string) {
		if s.err != nil {
			return
		}
		s.err = store.Put(key, bytes.NewReader([]byte(content)))
	}
	pdfStub := func(title string) string {
		return "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]>>endobj\ntrailer<</Root 1 0 R>>\n%% " + title + " (демо-файл TeenTechEd)\n%%EOF"
	}
	putFile("seed/essay-v2.pdf", pdfStub("Мотивационное эссе v2"))
	putFile("seed/passport.pdf", pdfStub("Паспорт"))
	putFile("seed/transcript.pdf", pdfStub("Транскрипт оценок"))
	putFile("seed/symbat-b1.pdf", pdfStub("Сертификат B1 немецкий"))

	newAttachment := func(owner, uploadedBy, kind, title, category, fileKey, url, mime string, size int) {
		s.exec(`INSERT INTO attachments (owner_id, uploaded_by, kind, title, category, file_key, url, mime_type, size_bytes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, owner, uploadedBy, kind, title, category, fileKey, url, mime, size)
	}
	newAttachment(tina, tina, "file", "Мотивационное эссе v2.pdf", "essay", "seed/essay-v2.pdf", "", "application/pdf", 214000)
	newAttachment(tina, tina, "file", "Паспорт.pdf", "passport", "seed/passport.pdf", "", "application/pdf", 143000)
	newAttachment(tina, tina, "file", "Транскрипт оценок.pdf", "transcript", "seed/transcript.pdf", "", "application/pdf", 86000)
	newAttachment(tina, mentor, "link", "Требования Tsinghua для иностранцев", "link", "", "https://www.tsinghua.edu.cn/en/Admissions.htm", "", 0)
	newAttachment(tina, mentor, "link", "Гайд по гранту CSC", "link", "", "https://www.campuschina.org", "", 0)
	newAttachment(symbat, symbat, "file", "Сертификат B1 немецкий.pdf", "other", "seed/symbat-b1.pdf", "", "application/pdf", 92000)

	// ---------- Учётные данные вузов (pgcrypto) ----------
	newCred := func(applicant, uni, portal, login, password, notes string) {
		var uniArg any
		if uni != "" {
			uniArg = uni
		}
		s.exec(`INSERT INTO credentials (applicant_id, university_id, portal_name, login_enc, password_enc, notes)
			VALUES ($1,$2,$3, pgp_sym_encrypt($4,$7), pgp_sym_encrypt($5,$7), $6)`,
			applicant, uniArg, portal, login, password, notes, s.key)
	}
	newCred(tina, tsinghua, "Tsinghua Application Portal", "tina.alieva@mail.com", "Qz7#mNp2!vX", "Аккаунт создан 12.06, подача через портал вуза")
	newCred(tina, "", "CSC Scholarship Portal", "tina2026", "Csc#2026!Tt", "Грант CSC, тип B, агентский номер уточнить у МЗК")

	// ---------- Чаты ----------
	newConv := func(typ, title, creator string, members ...string) string {
		var id string
		s.row(&id, `INSERT INTO conversations (type, title, created_by) VALUES ($1,$2,$3) RETURNING id`, typ, title, creator)
		for _, m := range members {
			s.exec(`INSERT INTO conversation_members (conversation_id, user_id, last_read_at) VALUES ($1,$2,$3)`, id, m, day(-60))
		}
		return id
	}
	newMsg := func(conv, sender, body string, minutesAgo int) {
		s.exec(`INSERT INTO messages (conversation_id, sender_id, body, created_at) VALUES ($1,$2,$3,$4)`,
			conv, sender, body, time.Now().Add(-time.Duration(minutesAgo)*time.Minute))
	}

	convTinaMentor := newConv("direct", "", mentor, tina, mentor)
	newMsg(convTinaMentor, mentor, "Привет, Тина! Посмотрела твой черновик мотивационного эссе 👀", 64)
	newMsg(convTinaMentor, mentor, "Второй абзац сильный, но давай усилим вступление — добавь конкретный пример.", 63)
	newMsg(convTinaMentor, tina, "Поняла! Перепишу вступление сегодня вечером и загружу во «Вложения»", 61)
	newMsg(convTinaMentor, mentor, "Отлично. Дедлайн по эссе близко, успеваем. Загрузишь — я сразу гляну.", 60)

	convTinaAdmin := newConv("direct", "", superAdmin, tina, superAdmin)
	newMsg(convTinaAdmin, superAdmin, "Тина, добро пожаловать в TeenTechEd! Договор подписан, ментор назначен.", 60*24)
	newMsg(convTinaAdmin, tina, "Спасибо! Уже познакомились с Алией, начали работу над документами.", 60*23)

	convGroup := newConv("group", "Китай 2026", mentor, tina, kairat, mentor, superAdmin)
	newMsg(convGroup, mentor, "Всем привет! Здесь координируем подачи в китайские вузы на 2026 год.", 60*48)
	newMsg(convGroup, kairat, "Дедлайн CSC перенесли? Видел новость в чате университета.", 60*30)
	newMsg(convGroup, mentor, "Да, для типа B срок сдвинулся на 2 недели позже. Обновила дедлайны в задачах.", 60*29)

	convMentorAdmin := newConv("direct", "", superAdmin, mentor, superAdmin)
	newMsg(convMentorAdmin, superAdmin, "Алия, к тебе на следующей неделе добавим ещё одного студента (Германия).", 60*5)
	newMsg(convMentorAdmin, mentor, "Приняла. По Сымбат уже собрали документы на APS.", 60*4)

	convSymbatMentor := newConv("direct", "", mentor, symbat, mentor)
	newMsg(convSymbatMentor, symbat, "Алия, записалась на TestDaF на следующий месяц!", 60*8)
	newMsg(convSymbatMentor, mentor, "Отлично! Тогда на этой неделе начнём пробные задания по чтению.", 60*7)

	// ---------- Встречи ----------
	newMeeting := func(applicant, mnt, title, desc string, start time.Time, durMin int, link, recording, transcript, status string) {
		s.exec(`INSERT INTO meetings (applicant_id, mentor_id, title, description, starts_at, ends_at, meeting_link, recording_url, transcript_url, status, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$2)`,
			applicant, mnt, title, desc, start, start.Add(time.Duration(durMin)*time.Minute), link, recording, transcript, status)
	}
	at := func(offsetDays, hour int) time.Time {
		d := day(offsetDays)
		return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, time.Local)
	}
	newMeeting(tina, mentor, "Разбор эссе v2", "Пройдёмся по правкам вступления и структуре", at(1, 15), 45, "https://meet.google.com/ttd-tina-01", "", "", "scheduled")
	newMeeting(tina, mentor, "Стартовая встреча", "Знакомство и план работы", at(-38, 16), 60, "https://meet.google.com/ttd-tina-00", "https://drive.google.com/ttd-rec-001", "https://drive.google.com/ttd-tr-001", "completed")
	newMeeting(symbat, mentor, "Подготовка к TestDaF", "Стратегия по секции чтения", at(1, 17), 45, "https://meet.google.com/ttd-symbat-01", "", "", "scheduled")
	newMeeting(kairat, mentor, "Шорт-лист вузов", "Финализируем список", at(3, 14), 45, "https://meet.google.com/ttd-kairat-01", "", "", "scheduled")
	newMeeting(aigerim, mentor2, "Знакомство", "Стартовый созвон", at(2, 11), 60, "https://meet.google.com/ttd-aigerim-01", "", "", "scheduled")

	// ---------- Уведомления ----------
	newNotif := func(user, kind, title, body, link string) {
		s.exec(`INSERT INTO notifications (user_id, kind, title, body, link) VALUES ($1,$2,$3,$4,$5)`, user, kind, title, body, link)
	}
	newNotif(tina, "message", "Новое сообщение от Алии К.", "Правки по эссе — глянь абзац 2", "/chat")
	newNotif(tina, "deadline", "Дедлайн через 5 дней: Мотивационное эссе", "Этап Pre-Admission", "/tasks")
	newNotif(tina, "meeting", "Встреча завтра в 15:00", "Разбор эссе v2 с ментором", "/meetings")
	newNotif(mentor, "info", "Файл на проверку", "Тина загрузила «Мотивационное эссе v2.pdf»", "/students")
	newNotif(mentor, "meeting", "3 встречи на этой неделе", "Тина, Сымбат, Кайрат", "/meetings")
	newNotif(superAdmin, "info", "Новая заявка на roadmap", "Диас Мухамедов ждёт назначения шаблона", "/admin/users")

	_ = admin2
	_ = alisher
	_ = dias

	if s.err == nil {
		log.Println("сид: готово")
	}
	return s.err
}
