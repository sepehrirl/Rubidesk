package ir.redlighte.rubidesk.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items as gridItems
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowBack
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Contacts
import androidx.compose.material.icons.rounded.NotificationsNone
import androidx.compose.material.icons.rounded.Palette
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Send
import androidx.compose.material3.AssistChip
import androidx.compose.material3.AssistChipDefaults
import androidx.compose.material3.Card
import kotlinx.coroutines.launch
import kotlinx.coroutines.delay
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Button
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.PasswordVisualTransformation
import ir.redlighte.rubidesk.data.local.AppTokenStore
import ir.redlighte.rubidesk.data.remote.RubideskApi
import ir.redlighte.rubidesk.data.remote.RubideskApiException
import ir.redlighte.rubidesk.data.remote.isSecureApiBaseUrl
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.runtime.CompositionLocalProvider
import ir.redlighte.rubidesk.data.theme.ThemeCatalog
import ir.redlighte.rubidesk.data.theme.ThemePreset

private data class DemoChat(
    val name: String,
    val message: String,
    val time: String,
    val initials: String,
    val unread: Int = 0,
    val online: Boolean = false
)

private val demoChats = listOf(
    DemoChat("گروه برنامه‌نویس‌ها", "علی: نسخه جدید رو دیدی؟", "۱۲:۴۸", "پ", 3),
    DemoChat("امیر", "دمت گرم، عالی شده 🔥", "۱۱:۲۶", "ا", 0, true),
    DemoChat("توسعه‌دهندگان اندروید", "فایل پروژه ارسال شد", "۱۰:۵۹", "A", 12),
    DemoChat("مادر", "وقتی رسیدی خبر بده ❤️", "دیروز", "م", 0, true),
    DemoChat("اخبار فناوری", "آپدیت جدید منتشر شد", "دیروز", "ت", 2),
    DemoChat("یادداشت‌های ذخیره‌شده", "ایده‌های پروژه RubiDesk", "سه‌شنبه", "★")
)

@Composable
fun RubiDeskApp(
    themeId: String,
    onThemeSelected: (String) -> Unit
) {
    var selectedTab by rememberSaveable { mutableStateOf(0) }
    var selectedChat by rememberSaveable { mutableStateOf<String?>(null) }

    CompositionLocalProvider(LocalLayoutDirection provides LayoutDirection.Rtl) {
        Scaffold(
            modifier = Modifier.fillMaxSize(),
            containerColor = Color.Transparent,
            contentWindowInsets = WindowInsets.statusBars,
            bottomBar = {
                NavigationBar(
                    containerColor = MaterialTheme.colorScheme.surface.copy(alpha = 0.94f),
                    tonalElevation = 0.dp,
                    windowInsets = WindowInsets.navigationBars
                ) {
                    NavigationBarItem(
                        selected = selectedTab == 0,
                        onClick = { selectedTab = 0 },
                        icon = { Icon(Icons.Rounded.ChatBubbleOutline, contentDescription = null) },
                        label = { Text("گفتگوها") },
                        colors = navigationColors()
                    )
                    NavigationBarItem(
                        selected = selectedTab == 1,
                        onClick = { selectedTab = 1 },
                        icon = { Icon(Icons.Rounded.Contacts, contentDescription = null) },
                        label = { Text("مخاطبین") },
                        colors = navigationColors()
                    )
                    NavigationBarItem(
                        selected = selectedTab == 2,
                        onClick = { selectedTab = 2 },
                        icon = { Icon(Icons.Rounded.Palette, contentDescription = null) },
                        label = { Text("شخصی‌سازی") },
                        colors = navigationColors()
                    )
                }
            }
        ) { innerPadding ->
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(
                        Brush.verticalGradient(
                            listOf(
                                MaterialTheme.colorScheme.background,
                                MaterialTheme.colorScheme.background.copy(alpha = 0.96f),
                                MaterialTheme.colorScheme.surface
                            )
                        )
                    )
                    .padding(innerPadding)
            ) {
                AmbientGlow()
                when (selectedTab) {
                    0 -> if (selectedChat == null) {
                        ChatsScreen(onChatClick = { selectedChat = it })
                    } else {
                        ChatDetailScreen(
                            chat = demoChats.first { it.name == selectedChat },
                            onBack = { selectedChat = null }
                        )
                    }
                    1 -> ContactsScreen()
                    else -> ThemeStudioScreen(
                        selectedThemeId = themeId,
                        onThemeSelected = onThemeSelected
                    )
                }
            }
        }
    }
}

@Composable
private fun navigationColors() = NavigationBarItemDefaults.colors(
    selectedIconColor = MaterialTheme.colorScheme.primary,
    selectedTextColor = MaterialTheme.colorScheme.primary,
    indicatorColor = MaterialTheme.colorScheme.primary.copy(alpha = 0.14f),
    unselectedIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
    unselectedTextColor = MaterialTheme.colorScheme.onSurfaceVariant
)

@Composable
private fun AmbientGlow() {
    Box(modifier = Modifier.fillMaxSize()) {
        Box(
            modifier = Modifier
                .align(Alignment.TopEnd)
                .padding(top = 30.dp, end = 12.dp)
                .size(210.dp)
                .background(
                    Brush.radialGradient(
                        listOf(MaterialTheme.colorScheme.primary.copy(alpha = 0.16f), Color.Transparent)
                    ),
                    CircleShape
                )
        )
        Box(
            modifier = Modifier
                .align(Alignment.BottomStart)
                .padding(bottom = 70.dp, start = 4.dp)
                .size(180.dp)
                .background(
                    Brush.radialGradient(
                        listOf(MaterialTheme.colorScheme.secondary.copy(alpha = 0.10f), Color.Transparent)
                    ),
                    CircleShape
                )
        )
    }
}

@Composable
private fun ScreenHeader(
    title: String,
    subtitle: String,
    action: @Composable () -> Unit = {}
) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text(title, fontSize = 25.sp, fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.onBackground)
            Text(subtitle, fontSize = 12.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        action()
    }
}

@Composable
private fun ChatsScreen(onChatClick: (String) -> Unit) {
    var query by rememberSaveable { mutableStateOf("") }
    var selectedFilter by rememberSaveable { mutableStateOf("همه") }
    val filters = listOf("همه", "خوانده‌نشده", "شخصی", "گروه‌ها")
    val visibleChats = remember(query, selectedFilter) {
        demoChats.filter { chat ->
            val matchesQuery = chat.name.contains(query.trim(), ignoreCase = true) ||
                chat.message.contains(query.trim(), ignoreCase = true)
            val matchesFilter = when (selectedFilter) {
                "خوانده‌نشده" -> chat.unread > 0
                "شخصی" -> chat.name == "امیر" || chat.name == "مادر"
                "گروه‌ها" -> chat.name.contains("گروه") || chat.name.contains("توسعه‌دهندگان")
                else -> true
            }
            matchesQuery && matchesFilter
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 20.dp)
            .padding(top = 18.dp)
    ) {
        ScreenHeader(
            title = "RubiDesk",
            subtitle = "تجربه‌ای تازه برای گفتگوهای روبیکا",
            action = {
                IconButton(onClick = { }) {
                    Icon(
                        Icons.Rounded.NotificationsNone,
                        contentDescription = "اعلان‌ها",
                        tint = MaterialTheme.colorScheme.onSurface
                    )
                }
            }
        )

        Spacer(Modifier.height(20.dp))
        GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 20.dp) {
            Row(
                modifier = Modifier.padding(horizontal = 15.dp, vertical = 13.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Search, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.width(10.dp))
                BasicTextField(
                    value = query,
                    onValueChange = { query = it },
                    singleLine = true,
                    textStyle = MaterialTheme.typography.bodyMedium.copy(color = MaterialTheme.colorScheme.onSurface),
                    modifier = Modifier.weight(1f),
                    decorationBox = { innerTextField ->
                        Box {
                            if (query.isEmpty()) {
                                Text("جست‌وجوی گفتگوها...", color = MaterialTheme.colorScheme.onSurfaceVariant, fontSize = 14.sp)
                            }
                            innerTextField()
                        }
                    }
                )
                if (query.isNotEmpty()) {
                    Text(
                        "پاک",
                        color = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.clickable { query = "" }
                    )
                }
            }
        }

        Spacer(Modifier.height(16.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            filters.forEach { filter ->
                AssistChip(
                    onClick = { selectedFilter = filter },
                    label = {
                        Text(
                            filter,
                            color = if (selectedFilter == filter) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                            fontSize = 12.sp
                        )
                    },
                    colors = AssistChipDefaults.assistChipColors(
                        containerColor = if (selectedFilter == filter) MaterialTheme.colorScheme.primary.copy(alpha = 0.12f) else MaterialTheme.colorScheme.surface.copy(alpha = 0.65f)
                    ),
                    border = null
                )
            }
        }

        Spacer(Modifier.height(18.dp))
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text("پیام‌های اخیر", fontWeight = FontWeight.SemiBold, fontSize = 17.sp)
            Text("۶ گفتگو", color = MaterialTheme.colorScheme.onSurfaceVariant, fontSize = 12.sp)
        }
        Spacer(Modifier.height(10.dp))

        LazyColumn(
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(bottom = 18.dp),
            verticalArrangement = Arrangement.spacedBy(9.dp)
        ) {
            items(visibleChats, key = { it.name }) { chat ->
                ChatRow(chat, onClick = { onChatClick(chat.name) })
            }
            if (visibleChats.isEmpty()) {
                item {
                    Text(
                        "گفتگویی پیدا نشد.",
                        modifier = Modifier.fillMaxWidth().padding(24.dp),
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }
        }
    }
}

@Composable
private fun ChatRow(chat: DemoChat, onClick: () -> Unit) {
    GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 22.dp) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .clickable(onClick = onClick)
                .padding(horizontal = 13.dp, vertical = 13.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Box(contentAlignment = Alignment.BottomStart) {
                Box(
                    modifier = Modifier
                        .size(52.dp)
                        .clip(CircleShape)
                        .background(
                            Brush.linearGradient(
                                listOf(
                                    MaterialTheme.colorScheme.primary.copy(alpha = 0.36f),
                                    MaterialTheme.colorScheme.secondary.copy(alpha = 0.14f)
                                )
                            )
                        ),
                    contentAlignment = Alignment.Center
                ) {
                    Text(chat.initials, fontSize = 20.sp, fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.onSurface)
                }
                if (chat.online) {
                    Box(
                        modifier = Modifier
                            .size(12.dp)
                            .clip(CircleShape)
                            .background(MaterialTheme.colorScheme.primary)
                            .border(2.dp, MaterialTheme.colorScheme.surface, CircleShape)
                    )
                }
            }
            Spacer(Modifier.width(12.dp))
            Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(5.dp)) {
                Text(chat.name, fontWeight = FontWeight.SemiBold, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(chat.message, color = MaterialTheme.colorScheme.onSurfaceVariant, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            Spacer(Modifier.width(8.dp))
            Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(7.dp)) {
                Text(chat.time, color = MaterialTheme.colorScheme.onSurfaceVariant, fontSize = 10.sp)
                if (chat.unread > 0) {
                    Box(
                        modifier = Modifier
                            .clip(CircleShape)
                            .background(MaterialTheme.colorScheme.primary)
                            .padding(horizontal = 7.dp, vertical = 3.dp)
                    ) {
                        Text(chat.unread.toString(), color = Color(0xFF07130E), fontSize = 10.sp, fontWeight = FontWeight.Bold)
                    }
                } else {
                    Spacer(Modifier.height(12.dp))
                }
            }
        }
    }
}

@Composable
private fun ChatDetailScreen(
    chat: DemoChat,
    onBack: () -> Unit
) {
    var draft by rememberSaveable(chat.name) { mutableStateOf("") }
    var messages by remember(chat.name) {
        mutableStateOf(
            listOf(
                ir.redlighte.rubidesk.data.chat.ChatMessage("1", chat.message, false, chat.time),
                ir.redlighte.rubidesk.data.chat.ChatMessage("2", "این محیط فعلاً نمایشی است؛ پیام‌ها فقط روی همین صفحه ساخته می‌شوند.", false, "۱۲:۴۰")
            )
        )
    }

    Column(
        modifier = Modifier.fillMaxSize().padding(horizontal = 16.dp).padding(top = 8.dp, bottom = 8.dp)
    ) {
        GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 22.dp) {
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.Rounded.ArrowBack, contentDescription = "بازگشت")
                }
                Box(
                    modifier = Modifier.size(42.dp).clip(CircleShape)
                        .background(MaterialTheme.colorScheme.primary.copy(alpha = 0.18f)),
                    contentAlignment = Alignment.Center
                ) {
                    Text(chat.initials, fontWeight = FontWeight.Bold)
                }
                Spacer(Modifier.width(10.dp))
                Column(modifier = Modifier.weight(1f)) {
                    Text(chat.name, fontWeight = FontWeight.SemiBold)
                    Text(
                        if (chat.online) "آنلاین" else "گفتگوی آزمایشی",
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        fontSize = 11.sp
                    )
                }
            }
        }

        Spacer(Modifier.height(12.dp))
        Text(
            "گفتگوی آزمایشی · پیام‌ها به روبیکا ارسال نمی‌شوند",
            modifier = Modifier.fillMaxWidth().padding(vertical = 5.dp),
            color = MaterialTheme.colorScheme.onSurfaceVariant,
            fontSize = 11.sp
        )
        LazyColumn(
            modifier = Modifier.weight(1f).fillMaxWidth(),
            contentPadding = PaddingValues(vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            items(messages, key = { it.id }) { message ->
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = if (message.isOutgoing) Arrangement.Start else Arrangement.End
                ) {
                    Surface(
                        shape = RoundedCornerShape(
                            topStart = 18.dp, topEnd = 18.dp,
                            bottomStart = if (message.isOutgoing) 5.dp else 18.dp,
                            bottomEnd = if (message.isOutgoing) 18.dp else 5.dp
                        ),
                        color = if (message.isOutgoing)
                            MaterialTheme.colorScheme.primary.copy(alpha = 0.20f)
                        else MaterialTheme.colorScheme.surface.copy(alpha = 0.86f),
                        modifier = Modifier.fillMaxWidth(0.84f)
                    ) {
                        Column(Modifier.padding(horizontal = 14.dp, vertical = 10.dp)) {
                            Text(message.text, color = MaterialTheme.colorScheme.onSurface, fontSize = 14.sp)
                            Text(
                                message.time,
                                modifier = Modifier.align(Alignment.End).padding(top = 4.dp),
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                fontSize = 10.sp
                            )
                        }
                    }
                }
            }
        }

        GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 24.dp) {
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                BasicTextField(
                    value = draft,
                    onValueChange = { draft = it },
                    modifier = Modifier.weight(1f).padding(horizontal = 6.dp, vertical = 10.dp),
                    textStyle = MaterialTheme.typography.bodyMedium.copy(color = MaterialTheme.colorScheme.onSurface),
                    decorationBox = { inner ->
                        Box {
                            if (draft.isEmpty()) Text("پیام آزمایشی بنویس...", color = MaterialTheme.colorScheme.onSurfaceVariant)
                            inner()
                        }
                    }
                )
                IconButton(
                    onClick = {
                        val updated = ir.redlighte.rubidesk.data.chat.appendOutgoingMessage(messages, draft, "الان")
                        if (updated !== messages) {
                            messages = updated
                            draft = ""
                        }
                    },
                    enabled = draft.isNotBlank()
                ) {
                    Icon(Icons.Rounded.Send, contentDescription = "ارسال پیام", tint = MaterialTheme.colorScheme.primary)
                }
            }
        }
    }
}

@Composable
private fun AppAccountCard(apiBase: String, onTokenChanged: (String?) -> Unit) {
    val context = LocalContext.current
    val tokenStore = remember(context) { AppTokenStore(context) }
    val validBase = isSecureApiBaseUrl(apiBase.trim().trimEnd('/'))
    var username by rememberSaveable { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var isRegister by rememberSaveable { mutableStateOf(false) }
    var accessToken by remember { mutableStateOf(tokenStore.read()) }
    var userId by rememberSaveable { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var error by rememberSaveable { mutableStateOf("") }
    var initializedBase by rememberSaveable { mutableStateOf("") }
    val scope = rememberCoroutineScope()

    LaunchedEffect(apiBase) {
        if (validBase && initializedBase != apiBase) {
            initializedBase = apiBase
            val saved = tokenStore.read()
            if (saved != null) {
                try {
                    val session = RubideskApi(apiBase.trim().trimEnd('/')).appSession(saved)
                    accessToken = saved
                    onTokenChanged(saved)
                    userId = session.optString("user_id")
                    error = ""
                } catch (_: Exception) {
                    tokenStore.clear()
                    accessToken = null
                    onTokenChanged(null)
                    userId = ""
                }
            }
        }
    }

    fun showApiError(exception: Exception): String = when (exception) {
        is RubideskApiException -> when (exception.statusCode) {
            400 -> "اطلاعات واردشده معتبر نیست."
            401 -> "نام کاربری یا رمز عبور اشتباه است."
            409 -> "این نام کاربری قبلاً انتخاب شده است."
            429 -> "تعداد درخواست‌ها زیاد است؛ ۱۵ دقیقه دیگر دوباره تلاش کن."
            else -> "خطای سرویس: ${exception.errorCode}"
        }
        else -> exception.message ?: "ارتباط با سرویس برقرار نشد."
    }

    GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 22.dp) {
        Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text("حساب کاربری RubiDesk", fontWeight = FontWeight.SemiBold)
            if (accessToken != null) {
                Text("وارد شده‌ای", color = MaterialTheme.colorScheme.primary, fontWeight = FontWeight.SemiBold)
                if (userId.isNotBlank()) Text("شناسه کاربر: $userId", fontSize = 12.sp, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Button(
                    onClick = {
                        val currentToken = accessToken ?: return@Button
                        scope.launch {
                            busy = true
                            error = ""
                            try {
                                RubideskApi(apiBase.trim().trimEnd('/')).logout(currentToken)
                            } catch (e: Exception) {
                                error = "نشست از سرور تأیید نشد؛ توکن محلی پاک شد. ${showApiError(e)}"
                            } finally {
                                tokenStore.clear()
                                accessToken = null
                                onTokenChanged(null)
                                userId = ""
                                password = ""
                                busy = false
                            }
                        }
                    },
                    enabled = !busy && validBase,
                    modifier = Modifier.fillMaxWidth()
                ) { Text("خروج از حساب") }
            } else {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    AssistChip(onClick = { isRegister = false; error = "" }, label = { Text("ورود") })
                    AssistChip(onClick = { isRegister = true; error = "" }, label = { Text("ثبت‌نام") })
                }
                OutlinedTextField(
                    value = username,
                    onValueChange = { username = it },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    label = { Text("نام کاربری") },
                    supportingText = { Text("۳ تا ۳۲ نویسه انگلیسی، عدد، نقطه، خط تیره یا زیرخط") }
                )
                OutlinedTextField(
                    value = password,
                    onValueChange = { password = it },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    label = { Text("رمز عبور") },
                    supportingText = { Text("حداقل ۱۲ نویسه") }
                )
                Button(
                    onClick = {
                        scope.launch {
                            busy = true
                            error = ""
                            try {
                                val api = RubideskApi(apiBase.trim().trimEnd('/'))
                                val result = if (isRegister) api.register(username.trim(), password) else api.login(username.trim(), password)
                                val newToken = result.getString("access_token")
                                tokenStore.save(newToken)
                                accessToken = newToken
                                onTokenChanged(newToken)
                                userId = result.optString("user_id")
                                password = ""
                            } catch (e: Exception) {
                                error = showApiError(e)
                            } finally {
                                busy = false
                            }
                        }
                    },
                    enabled = !busy && validBase && username.isNotBlank() && password.length >= 12,
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Text(if (busy) "در حال ارتباط..." else if (isRegister) "ساخت حساب" else "ورود به حساب")
                }
            }
            if (busy) CircularProgressIndicator(modifier = Modifier.align(Alignment.CenterHorizontally))
            if (error.isNotBlank()) Text(error, color = MaterialTheme.colorScheme.error, fontSize = 12.sp)
            Text(
                "توکن نشست فقط به‌صورت رمزنگاری‌شده با Android Keystore روی دستگاه نگهداری می‌شود.",
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                fontSize = 11.sp,
                lineHeight = 17.sp
            )
        }
    }
}

@Composable
private fun ContactsScreen() {
    var appAccessToken by remember { mutableStateOf<String?>(null) }
    var apiBase by rememberSaveable { mutableStateOf("") }
    var phone by rememberSaveable { mutableStateOf("") }
    var code by rememberSaveable { mutableStateOf("") }
    var attemptId by rememberSaveable { mutableStateOf("") }
    var challengeId by rememberSaveable { mutableStateOf("") }
    var status by rememberSaveable { mutableStateOf("signed_out") }
    var authErrorCode by rememberSaveable { mutableStateOf("") }
    var hint by rememberSaveable { mutableStateOf("") }
    var error by rememberSaveable { mutableStateOf("") }
    var busy by rememberSaveable { mutableStateOf(false) }
    val scope = rememberCoroutineScope()

    fun requireAppToken(): String = appAccessToken ?: throw IllegalStateException("ابتدا وارد حساب RubiDesk شو.")

    fun runRequest(action: suspend () -> org.json.JSONObject) {
        scope.launch {
            busy = true
            error = ""
            try {
                val result = action()
                status = when (val next = result.optString("status", status)) {
                    "verification_submitted" -> "authenticating"
                    else -> next
                }
                attemptId = result.optString("attempt_id", attemptId)
                challengeId = result.optString("challenge_id", challengeId)
                hint = result.optString("hint", hint)
                authErrorCode = result.optString("error")
            } catch (e: Exception) {
                error = when (e) {
                    is ir.redlighte.rubidesk.data.remote.RubideskApiException ->
                        "خطای سرویس: ${e.errorCode} (کد ${e.statusCode})"
                    else -> e.message ?: "ارتباط با سرویس برقرار نشد."
                }
            } finally {
                busy = false
            }
        }
    }

    LaunchedEffect(status, apiBase, appAccessToken) {
        if (status == "starting" || status == "restoring" || status == "authenticating") {
            val appToken = appAccessToken ?: run { error = "ابتدا وارد حساب RubiDesk شو."; return@LaunchedEffect }
            val api = ir.redlighte.rubidesk.data.remote.RubideskApi(apiBase.trim().trimEnd('/'))
            repeat(200) {
                delay(1_500)
                try {
                    val snapshot = api.authStatus(appToken)
                    status = snapshot.optString("status", status)
                    attemptId = snapshot.optString("attempt_id", attemptId)
                    challengeId = snapshot.optString("challenge_id", challengeId)
                    hint = snapshot.optString("hint", hint)
                    authErrorCode = snapshot.optString("error")
                    if (status !in listOf("starting", "restoring", "authenticating")) return@LaunchedEffect
                } catch (e: Exception) {
                    error = when (e) {
                        is ir.redlighte.rubidesk.data.remote.RubideskApiException ->
                            "خطای سرویس: ${e.errorCode} (کد ${e.statusCode})"
                        else -> e.message ?: "بررسی وضعیت ورود ناموفق بود."
                    }
                    return@LaunchedEffect
                }
            }
            if (status == "starting" || status == "restoring" || status == "authenticating") {
                error = "مهلت انتظار برای تأیید ورود تمام شد؛ وضعیت را دوباره بررسی کن."
            }
        }
    }

    val validBase = ir.redlighte.rubidesk.data.remote.isSecureApiBaseUrl(apiBase.trim().trimEnd('/'))
    Column(
        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(top = 18.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        ScreenHeader("اتصال حساب", "ورود امن به حساب روبیکا")
        AppAccountCard(apiBase = apiBase, onTokenChanged = { token ->
            appAccessToken = token
            if (token == null) {
                status = "signed_out"
                authErrorCode = ""
                attemptId = ""
                challengeId = ""
                code = ""
            }
        })
        GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 22.dp) {
            Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text("آدرس درگاه RubiDesk", fontWeight = FontWeight.SemiBold)
                OutlinedTextField(
                    value = apiBase,
                    onValueChange = { apiBase = it },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    placeholder = { Text("https://your-worker.workers.dev") },
                    supportingText = { Text("فقط آدرس HTTPS؛ توکن محرمانه داخل برنامه وارد نمی‌شود.") }
                )
                Text("شماره موبایل", fontWeight = FontWeight.SemiBold)
                OutlinedTextField(
                    value = phone,
                    onValueChange = { phone = it },
                    modifier = Modifier.fillMaxWidth(),
                    singleLine = true,
                    placeholder = { Text("+98912...") }
                )
                Button(
                    onClick = {
                        val api = ir.redlighte.rubidesk.data.remote.RubideskApi(apiBase.trim().trimEnd('/'))
                        runRequest { api.startLogin(phone.trim(), requireAppToken()) }
                    },
                    enabled = !busy && validBase && appAccessToken != null && phone.isNotBlank() && status !in listOf("starting", "restoring", "awaiting_verification", "authenticating", "authenticated"),
                    modifier = Modifier.fillMaxWidth()
                ) { Text("درخواست کد تأیید") }

                if (status in listOf("starting", "restoring", "awaiting_verification", "authenticating", "authenticated", "failed", "disconnected")) {
                    Text("وضعیت: " + when (status) {
                        "starting" -> "در حال شروع ورود"
                        "restoring" -> "در حال بازیابی نشست ذخیره‌شده"
                        "awaiting_verification" -> "منتظر کد تأیید"
                        "authenticating" -> "در حال تأیید حساب"
                        "authenticated" -> "حساب متصل شد"
                        "disconnected" -> "اتصال قطع شد"
                        "failed" -> "ورود ناموفق"
                        else -> status
                    }, fontWeight = FontWeight.SemiBold, color = MaterialTheme.colorScheme.primary)
                }
                if (appAccessToken != null && validBase && status !in listOf("starting", "restoring", "awaiting_verification", "authenticating", "authenticated")) {
                    OutlinedButton(
                        onClick = {
                            val api = ir.redlighte.rubidesk.data.remote.RubideskApi(apiBase.trim().trimEnd('/'))
                            runRequest { api.restoreSession(requireAppToken()) }
                        },
                        enabled = !busy,
                        modifier = Modifier.fillMaxWidth()
                    ) { Text("بازیابی نشست ذخیره‌شده") }
                }
                if (authErrorCode == "restore_temporarily_unavailable") {
                    Text("ارتباط با روبیکا موقتاً برقرار نشد؛ نشست حفظ شده و می‌توانی بازیابی را دوباره امتحان کنی.", color = MaterialTheme.colorScheme.error, fontSize = 12.sp)
                } else if (authErrorCode == "saved_session_rejected" || authErrorCode == "saved_session_invalid") {
                    Text("نشست ذخیره‌شده معتبر نیست؛ برای اتصال دوباره باید ورود تازه انجام شود.", color = MaterialTheme.colorScheme.error, fontSize = 12.sp)
                }
                if (status == "awaiting_verification") {
                    if (hint.isNotBlank()) Text("راهنما: $hint", color = MaterialTheme.colorScheme.onSurfaceVariant)
                    OutlinedTextField(
                        value = code,
                        onValueChange = { code = it },
                        modifier = Modifier.fillMaxWidth(),
                        singleLine = true,
                        label = { Text("کد تأیید روبیکا") }
                    )
                    Button(
                        onClick = {
                            val api = ir.redlighte.rubidesk.data.remote.RubideskApi(apiBase.trim().trimEnd('/'))
                            runRequest { api.submitVerification(attemptId, challengeId, code.trim(), requireAppToken()) }
                        },
                        enabled = !busy && appAccessToken != null && code.isNotBlank() && attemptId.isNotBlank() && challengeId.isNotBlank(),
                        modifier = Modifier.fillMaxWidth()
                    ) { Text("ارسال کد") }
                }
                Button(
                    onClick = {
                        val api = ir.redlighte.rubidesk.data.remote.RubideskApi(apiBase.trim().trimEnd('/'))
                        runRequest { api.authStatus(requireAppToken()) }
                    },
                    enabled = !busy && validBase && appAccessToken != null,
                    modifier = Modifier.fillMaxWidth()
                ) { Text("به‌روزرسانی وضعیت") }
                if (busy) CircularProgressIndicator(modifier = Modifier.align(Alignment.CenterHorizontally))
                if (error.isNotBlank()) Text(error, color = MaterialTheme.colorScheme.error, fontSize = 12.sp)
            }
        }
        GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 22.dp) {
            Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(7.dp)) {
                Text("نکته امنیتی", fontWeight = FontWeight.SemiBold)
                Text(
                    "کد تأیید را فقط در همین صفحه وارد کن؛ آن را برای هیچ‌کس ارسال نکن. درگاه فعلی هنوز به سرور زنده متصل نیست و تا زمان راه‌اندازی امن بک‌اند، ورود واقعی انجام نمی‌شود.",
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    fontSize = 12.sp,
                    lineHeight = 19.sp
                )
            }
        }
    }
}

@Composable
private fun ThemeStudioScreen(
    selectedThemeId: String,
    onThemeSelected: (String) -> Unit
) {
    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 20.dp)
            .padding(top = 18.dp)
    ) {
        ScreenHeader("Theme Studio", "ظاهر RubiDesk را مطابق سلیقه‌ات بساز")
        Spacer(Modifier.height(18.dp))
        GlassPanel(modifier = Modifier.fillMaxWidth(), corner = 22.dp) {
            Row(
                modifier = Modifier.padding(16.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(
                    modifier = Modifier
                        .size(46.dp)
                        .clip(RoundedCornerShape(15.dp))
                        .background(Brush.linearGradient(listOf(MaterialTheme.colorScheme.primary, MaterialTheme.colorScheme.secondary))),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(Icons.Rounded.Palette, contentDescription = null, tint = Color.White)
                }
                Spacer(Modifier.width(13.dp))
                Column {
                    Text("۱۲ تم آماده", fontWeight = FontWeight.Bold, fontSize = 15.sp)
                    Text("تم انتخابی روی کل محیط اعمال می‌شود", color = MaterialTheme.colorScheme.onSurfaceVariant, fontSize = 11.sp)
                }
            }
        }
        Spacer(Modifier.height(16.dp))
        LazyVerticalGrid(
            columns = GridCells.Fixed(2),
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(bottom = 18.dp),
            horizontalArrangement = Arrangement.spacedBy(11.dp),
            verticalArrangement = Arrangement.spacedBy(11.dp)
        ) {
            gridItems(ThemeCatalog.presets, key = { it.id }) { preset ->
                ThemeCard(
                    preset = preset,
                    selected = preset.id == selectedThemeId,
                    onClick = { onThemeSelected(preset.id) }
                )
            }
        }
    }
}

@Composable
private fun ThemeCard(
    preset: ThemePreset,
    selected: Boolean,
    onClick: () -> Unit
) {
    val accent = Color(preset.accent)
    val background = Color(preset.background)
    val surface = Color(preset.surface)
    Card(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .then(
                if (selected) Modifier.border(2.dp, MaterialTheme.colorScheme.primary, RoundedCornerShape(21.dp))
                else Modifier
            ),
        shape = RoundedCornerShape(21.dp),
        colors = CardDefaults.cardColors(containerColor = surface.copy(alpha = 0.94f)),
        elevation = CardDefaults.cardElevation(defaultElevation = 0.dp)
    ) {
        Column(modifier = Modifier.padding(10.dp)) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(76.dp)
                    .clip(RoundedCornerShape(14.dp))
                    .background(
                        Brush.linearGradient(
                            listOf(background, surface, accent.copy(alpha = 0.50f))
                        )
                    )
            ) {
                Box(
                    modifier = Modifier
                        .align(Alignment.BottomEnd)
                        .padding(9.dp)
                        .size(24.dp)
                        .clip(CircleShape)
                        .background(accent)
                )
                if (selected) {
                    Icon(
                        Icons.Rounded.Check,
                        contentDescription = "تم انتخاب شده",
                        tint = if (preset.isDark) Color.White else Color(0xFF15221C),
                        modifier = Modifier.align(Alignment.TopEnd).padding(8.dp)
                    )
                }
            }
            Spacer(Modifier.height(10.dp))
            Text(preset.name, fontWeight = FontWeight.SemiBold, fontSize = 12.sp, color = if (preset.isDark) Color.White else Color(0xFF17211D), maxLines = 1)
            Text(preset.subtitle, fontSize = 10.sp, color = if (preset.isDark) Color(0xFFB7C7BF) else Color(0xFF58655F))
        }
    }
}

@Composable
private fun GlassPanel(
    modifier: Modifier = Modifier,
    corner: androidx.compose.ui.unit.Dp = 18.dp,
    content: @Composable () -> Unit
) {
    Surface(
        modifier = modifier
            .shadow(12.dp, RoundedCornerShape(corner))
            .border(
                width = 1.dp,
                color = MaterialTheme.colorScheme.onSurface.copy(alpha = 0.12f),
                shape = RoundedCornerShape(corner)
            ),
        shape = RoundedCornerShape(corner),
        color = MaterialTheme.colorScheme.surface.copy(alpha = 0.78f),
        tonalElevation = 1.dp,
        shadowElevation = 0.dp
    ) {
        content()
    }
}
