import { ChatSidebar } from "../features/chats/ChatSidebar";
import { ChatWindow } from "../features/chats/ChatWindow";
import { useChatsPage } from "../features/chats/model/useChatsPage";
import { Icon } from "../shared/ui/Icon";

export function ChatsPage() {
  const page = useChatsPage();
  const activeChat = page.activeChat;

  return (
    <main className={`workspace ${page.chatId ? "workspace--chat-open" : ""}`}>
      {page.user && (
        <ChatSidebar
          chats={page.chats}
          user={page.user}
          selectedChatId={page.chatId}
          loading={page.loadingChats}
          error={page.chatListError}
          realtimeConnected={page.realtimeConnected}
          onSelect={page.selectChat}
          onChatOpened={page.handleChatOpened}
          onRetry={() => void page.refreshChats()}
          onLogout={page.handleLogout}
        />
      )}
      <section className="workspace-main">
        {page.notice && (
          <div className="toast toast--success" role="status">
            <Icon name="check" size={17} />
            {page.notice}
            <button
              className="icon-button"
              type="button"
              onClick={() => page.setNotice("")}
              aria-label="Закрыть уведомление"
            >
              <Icon name="close" size={16} />
            </button>
          </div>
        )}
        {activeChat && page.user ? (
          <ChatWindow
            key={activeChat.id}
            chat={activeChat}
            user={page.user}
            messages={page.messages}
            loading={page.loadingMessages}
            loadingOlder={page.loadingOlder}
            sending={page.sending}
            hasOlder={page.hasOlder}
            error={page.messageError}
            onSend={page.submitMessage}
            onLoadOlder={page.loadOlderMessages}
            onRetry={() => void page.refreshMessages(activeChat.id)}
            onMembershipChanged={() => void page.refreshChats()}
            onBack={() => page.navigate("/chats")}
          />
        ) : (
          <WelcomePanel />
        )}
      </section>
    </main>
  );
}

function WelcomePanel() {
  return (
    <div className="welcome-panel">
      <div className="welcome-art">
        <span className="welcome-art__sun" />
        <span className="welcome-art__leaf welcome-art__leaf--one" />
        <span className="welcome-art__leaf welcome-art__leaf--two" />
        <span className="welcome-art__book">
          <Icon name="message" size={32} />
        </span>
      </div>
      <span className="eyebrow">ПРОСТРАНСТВО ДЛЯ ОБЩИХ ИДЕЙ</span>
      <h2>
        Учиться интереснее,
        <br />
        когда вы <em>вместе.</em>
      </h2>
      <p>Выберите чат слева или начните новый разговор с участником вашей учебной группы</p>
      <div className="welcome-tip">
        <Icon name="spark" size={16} />
        <span>Маленький вопрос может стать началом большой идеи</span>
      </div>
    </div>
  );
}
