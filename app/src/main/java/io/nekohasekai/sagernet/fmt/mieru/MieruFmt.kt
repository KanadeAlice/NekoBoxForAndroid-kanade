/******************************************************************************
 * Copyright (C) 2022 by nekohasekai <contact-git@sekai.icu>                  *
 *                                                                            *
 * This program is free software: you can redistribute it and/or modify       *
 * it under the terms of the GNU General Public License as published by       *
 * the Free Software Foundation, either version 3 of the License, or          *
 *  (at your option) any later version.                                       *
 *                                                                            *
 * This program is distributed in the hope that it will be useful,            *
 * but WITHOUT ANY WARRANTY; without even the implied warranty of             *
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the              *
 * GNU General Public License for more details.                               *
 *                                                                            *
 * You should have received a copy of the GNU General Public License          *
 * along with this program. If not, see <http://www.gnu.org/licenses/>.       *
 *                                                                            *
 ******************************************************************************/

package io.nekohasekai.sagernet.fmt.mieru

import io.nekohasekai.sagernet.ktx.toStringPretty
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import org.json.JSONArray
import org.json.JSONObject

// mierus://username:password@server?parameter_list
// https://github.com/enfein/mieru/blob/main/docs/client-install.md#simple-sharing-link
fun parseMieru(url: String): List<MieruBean> {
    val link = url.replace("mierus://", "https://").toHttpUrlOrNull()
        ?: error("invalid mieru link $url")

    // port and protocol repeat and pair up by position, so a link carries one server per pair.
    val ports = link.queryParameterValues("port").filterNotNull()
    val protocols = link.queryParameterValues("protocol").filterNotNull()
    if (ports.isEmpty() || ports.size != protocols.size) {
        error("mieru link needs as many port as protocol parameters: $url")
    }

    val baseName = link.fragment ?: link.queryParameter("profile") ?: link.host
    val linkMtu = link.queryParameter("mtu")?.toIntOrNull()

    return ports.mapIndexed { index, portSpec ->
        MieruBean().apply {
            serverAddress = link.host
            // A range means the server listens on all of them; one is enough to connect, and
            // serverPort holds a single port. Keep the range in the name so it stays visible.
            serverPort = portSpec.substringBefore('-').toIntOrNull()
                ?: error("invalid port $portSpec in mieru link $url")
            protocol = protocols[index].uppercase()
            username = link.username
            password = link.password
            linkMtu?.let { mtu = it }
            name = "$baseName:$portSpec/$protocol"
        }
    }
}

fun MieruBean.buildMieruConfig(port: Int): String {
    val serverInfo = JSONArray().apply {
        put(JSONObject().apply {
            put("ipAddress", finalAddress)
            put("portBindings", JSONArray().apply {
                put(JSONObject().apply {
                    put("port", finalPort)
                    put("protocol", protocol)
                })
            })
        })
    }
    return JSONObject().apply {
        put("activeProfile", "default")
        put("socks5Port", port)
        // TODO: follow NekoBox logging level.
        put("loggingLevel", "INFO")
        put("profiles", JSONArray().apply {
            put(JSONObject().apply {
                put("profileName", "default")
                put("user", JSONObject().apply {
                    put("name", username)
                    put("password", password)
                })
                put("servers", serverInfo)
                put("mtu", mtu)
            })
        })
    }.toStringPretty()
}
