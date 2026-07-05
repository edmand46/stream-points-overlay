export function Footer({lastMessage}: { lastMessage: string }) {
    return (
        <footer className="studio-footer">
            <span>{lastMessage}</span>
        </footer>
    );
}
