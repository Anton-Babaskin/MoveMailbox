MOVEMAILBOX ДЛЯ LINUX

1. Распакуйте архив целиком. Папка engine должна остаться рядом с movemailbox.
2. Запустите файл movemailbox: правая кнопка мыши → «Запустить как программу»
   или ./movemailbox в терминале. Название пункта зависит от вашей системы.
3. Страница программы откроется в браузере. Введите данные двух ящиков, проверьте
   подключения и запустите перенос.

Перенос не прерывается, если закрыть вкладку. Вернуться к нему: ещё раз запустите
movemailbox. Закрыть программу: кнопка «Завершить программу» на странице.
При запуске из терминала не закрывайте его до конца переноса.

Сервер без графики: ./movemailbox --open=false, страница будет по адресу
http://127.0.0.1:8080. Не открывайте этот порт в интернет: на странице нет входа
по паролю. С другого компьютера подключайтесь через SSH:
ssh -L 8080:127.0.0.1:8080 имя@сервер

Нужна система с glibc 2.28 или новее: Debian 10, Ubuntu 20.04, RHEL 8 и новее.

------------------------------------------------------------------------------

MOVEMAILBOX FOR LINUX

1. Unpack the whole archive. Keep the engine folder next to movemailbox.
2. Start the movemailbox file: right-click it and choose "Run as a Program", or
   run ./movemailbox in a terminal. The menu wording depends on your desktop.
3. Its page opens in your browser. Enter both mailboxes, check the connections and
   start the transfer.

Closing the tab does not stop a transfer: start movemailbox again to return to it.
To close the program, use "Quit the program" on its page. If you started it in a
terminal, keep the terminal open until the transfer ends.

A server without a desktop: ./movemailbox --open=false, then use
http://127.0.0.1:8080. Do not expose this port to the Internet: the page has no
login. From another computer connect over SSH:
ssh -L 8080:127.0.0.1:8080 user@server

Requires glibc 2.28 or later: Debian 10, Ubuntu 20.04, RHEL 8 and newer.

------------------------------------------------------------------------------

MOVEMAILBOX ДЛЯ LINUX (УКРАЇНСЬКОЮ)

1. Розпакуйте архів повністю. Папка engine має залишитися поруч із movemailbox.
2. Запустіть файл movemailbox: права кнопка миші → «Запустити як програму» або
   ./movemailbox у терміналі. Назва пункту залежить від вашої системи.
3. Сторінка програми відкриється в браузері. Введіть дані двох скриньок, перевірте
   підключення й запустіть перенесення.

Перенесення не зупиняється, якщо закрити вкладку. Повернутися: ще раз запустіть
movemailbox. Закрити програму: кнопка «Завершити програму» на сторінці.
Якщо запускали з термінала, не закривайте його до кінця перенесення.

Сервер без графіки: ./movemailbox --open=false, сторінка буде за адресою
http://127.0.0.1:8080. Не відкривайте цей порт в інтернет: на сторінці немає входу
за паролем. З іншого комп’ютера підключайтеся через SSH:
ssh -L 8080:127.0.0.1:8080 ім’я@сервер

Потрібна система з glibc 2.28 або новішою: Debian 10, Ubuntu 20.04, RHEL 8 і новіші.
