# Наполнение живого Synapse комнатой версии 9 для фикстуры миграции.
#
# Запускается внутри контейнера matrixdotorg/synapse (через gen.sh, SCENARIO=v9):
#   python /data/gen_fixture_v9.py http://localhost:8008 <registration_shared_secret>
#
# Комнаты v9 переезжают из старых установок Synapse. От v10 они отличаются правилами
# авторизации: уровни в power_levels могут быть строками с числом ("50"), а правила входа
# knock_restricted нет. Строки Synapse принимает только из федерации и старой истории:
# клиентский API проверяет power_levels схемой с целыми числами в любой версии комнаты.
# Сценарий «V9»: alice - создатель, bob и carol вступают по приглашению, alice выдает
# carol уровень 50 и поднимает порог m.room.name до 75, carol меняет тему, alice удаляет
# сообщение carol, dave входит и выгоняется, алиас.

import json
import sys

from gen_fixture import SERVER, call, login, register

PASSWORD = "fixture-password-1"


def send(room, txn, body, token):
    return call("PUT", f"/_matrix/client/v3/rooms/{room}/send/m.room.message/{txn}",
                {"msgtype": "m.text", "body": body}, token)["event_id"]


def main():
    bob_id, carol_id, dave_id = (f"@{u}:{SERVER}" for u in ("bob", "carol", "dave"))

    for user in ("alice", "bob", "carol", "dave"):
        register(user, PASSWORD)

    at = login("alice", PASSWORD, "ALICEDEV", "Alice desktop")["access_token"]
    bt = login("bob", PASSWORD, "BOBDEV", "Bob desktop")["access_token"]
    ct = login("carol", PASSWORD, "CAROLDEV", "Carol desktop")["access_token"]
    dt = login("dave", PASSWORD, "DAVEDEV", "Dave desktop")["access_token"]

    room = call("POST", "/_matrix/client/v3/createRoom", {
        "name": "Комната v9", "topic": "до переезда", "preset": "private_chat",
        "invite": [bob_id, carol_id], "room_version": "9",
    }, at)["room_id"]
    version = call("GET", f"/_matrix/client/v3/rooms/{room}/state/m.room.create", token=at)["room_version"]
    if version != "9":
        raise SystemExit(f"ожидали комнату v9: {room} {version}")

    call("POST", f"/_matrix/client/v3/join/{room}", {}, bt)
    call("POST", f"/_matrix/client/v3/join/{room}", {}, ct)
    call("PUT", f"/_matrix/client/v3/directory/room/%23v9:{SERVER}", {"room_id": room}, at)
    send(room, "a1", "привет из v9", at)
    send(room, "b1", "ответ bob", bt)

    levels = call("GET", f"/_matrix/client/v3/rooms/{room}/state/m.room.power_levels", token=at)
    stringy = dict(levels, state_default="50")
    call("PUT", f"/_matrix/client/v3/rooms/{room}/state/m.room.power_levels", stringy, at, ok=(400,))
    levels.setdefault("users", {})[carol_id] = 50
    levels.setdefault("events", {})["m.room.name"] = 75
    levels["state_default"] = 50
    call("PUT", f"/_matrix/client/v3/rooms/{room}/state/m.room.power_levels", levels, at)
    call("PUT", f"/_matrix/client/v3/rooms/{room}/state/m.room.topic", {"topic": "тема от carol"}, ct)
    call("PUT", f"/_matrix/client/v3/rooms/{room}/state/m.room.name", {"name": "от carol"}, ct, ok=(403,))

    secret = send(room, "c1", "лишнее сообщение carol", ct)
    call("PUT", f"/_matrix/client/v3/rooms/{room}/redact/{secret}/r1", {"reason": "модерация"}, at)
    send(room, "c2", "после модерации", ct)

    call("POST", f"/_matrix/client/v3/rooms/{room}/invite", {"user_id": dave_id}, at)
    call("POST", f"/_matrix/client/v3/join/{room}", {}, dt)
    send(room, "d1", "dave здесь", dt)
    call("POST", f"/_matrix/client/v3/rooms/{room}/kick", {"user_id": dave_id, "reason": "тест"}, at)

    print(json.dumps({"room_v9": room}))


if __name__ == "__main__":
    main()
