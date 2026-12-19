import { useEditor, EditorContent } from '@tiptap/react';
import StarterKit from '@tiptap/starter-kit';
import './Editor.css';

const Editor = ({ content, onUpdate }) => {
  const editor = useEditor({
    extensions: [StarterKit],
    content: content,
    onUpdate: ({ editor }) => {
      onUpdate(editor.getHTML()); // Или getMarkdown(), если подключить расширение
    },
  });

  if (!editor) return null;

  return (
    <div className="obsidian-editor">
      <div className="toolbar">
        <button onClick={() => editor.chain().focus().toggleBold().run()} className={editor.isActive('bold') ? 'is-active' : ''}>
          Bold
        </button>
        {/* Другие кнопки */}
      </div>
      <EditorContent editor={editor} />
    </div>
  );
};

export default Editor;