<p align="center"><img src="images/cover.jpg" width="100%" alt="Taskloom"></p>

<p align="center"><strong>مهمة واحدة وتعليمات خاصة بكل مساعد ذكاء اصطناعي.</strong></p>

<p align="center"><a href="https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest"><b>تنزيل</b></a> &nbsp; · &nbsp; <a href="cli.md">دليل سطر الأوامر</a> &nbsp; · &nbsp; <a href="../THIRD_PARTY_NOTICES.md">المصادر والتراخيص</a> &nbsp; · &nbsp; <a href="../LICENSE">MIT</a></p>

<p align="center"><a href="../README.md">English</a> · <a href="../README.zh-CN.md">简体中文</a> · <a href="README.es.md">Español</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.pt.md">Português</a> · <a href="README.ru.md">Русский</a> · <b>العربية</b> · <a href="README.ja.md">日本語</a></p>

يقسّم Taskloom المهمة إلى مراحل قابلة للتعديل. يمكنك الجمع بين 8 قوالب و17 مهارة مدمجة ومجلدات المهارات التي تحتوي على ملف `SKILL.md` لديك. يجري التخطيط على جهازك ولا يتطلب مفتاح API.

![شاشة التخطيط في Taskloom تعرض مراحل المقارنة والتطبيقات المختارة](images/desktop.png)

## تثبيت Taskloom

[نزّل أحدث إصدار](https://github.com/Harry-Yu-Shuhang/Taskloom/releases/latest) وفك ضغط الحزمة المناسبة لجهازك. افتح `Taskloom.app` على macOS 13 أو أحدث، أو `TaskloomDesktop.exe` على Windows، أو `TaskloomDesktop` على Linux.

يدعم تطبيق macOS معالجات Apple وIntel، ويحمل توقيعًا محليًا من نوع ad hoc ولم يحصل على توثيق Apple. على Windows وLinux بمعمارية amd64 أو arm64، يفتح التطبيق صفحة محلية مؤقتة في المتصفح على العنوان `127.0.0.1`.

## مقارنة ثلاثة تطبيقات لتدوين الملاحظات

> قارن بين Obsidian وJoplin وLogseq. أحتاج إلى تطبيق ملاحظات يعمل دون إنترنت على Mac وWindows ويتيح التصدير بصيغة Markdown.

1. افتح قالب **مقارنة الخيارات** واختر Codex. إذا كنت تستخدم Claude Code أيضًا، فأسند إليه مرحلة **فحص المصادر**.
2. اختر **معاينة المزامنة**. أكّد التغييرات فقط إذا أردت إنشاء روابط رمزية في مجلدات المهارات الخاصة بالتطبيقات.
3. اختر **عرض ونسخ**، ثم انسخ تعليمات كل تطبيق والصقها في المحادثة المناسبة. مرّر المصادر إلى Codex واختر **حفظ المسار** لاستخدام توزيع المهام نفسه لاحقًا.

تؤثر المزامنة في كل مشاريع التطبيق. عند تغيير المسار، يزيل Taskloom فقط الروابط التي أنشأها وبقيت دون تعديل. احتفظ بالمجلدات الأصلية في مكانها. قد يتطلب إنشاء الروابط إذنًا خاصًا في Windows، وقد تحتاج بعض التطبيقات إلى جلسة جديدة لتحميل المهارات.

## CLI

أضف المجلد الذي يحتوي على `taskloom` أو `taskloom.exe` إلى `PATH`. تعرض الأوامر التالية القوالب ثم تنشئ خطة لمراجعة الكود وتعرض التغييرات المتوقعة في Codex دون فتح الواجهة أو تعديل مجلدات التطبيق.

```sh
taskloom templates --json
taskloom plan --template review --lang ar --json
taskloom preview --template review --client codex --json
```
