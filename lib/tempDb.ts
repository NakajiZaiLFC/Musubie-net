// 仮のデータベース - リダイレクト時にlocalStorageで初期化

export interface User {
  id: string;
  name: string;
  email: string;
  createdAt: string;
}

export interface Post {
  id: string;
  userId: string;
  title: string;
  content: string;
  createdAt: string;
}

const DB_KEY = 'musubie_temp_db';
const DB_INITIALIZED_KEY = 'musubie_db_initialized';

// 初期データ
const getInitialData = () => ({
  users: [
    {
      id: 'user1',
      name: 'サンプルユーザー1',
      email: 'user1@example.com',
      createdAt: new Date().toISOString()
    },
    {
      id: 'user2',
      name: 'サンプルユーザー2',
      email: 'user2@example.com',
      createdAt: new Date().toISOString()
    }
  ] as User[],
  posts: [
    {
      id: 'post1',
      userId: 'user1',
      title: 'テスト投稿1',
      content: 'これは仮のデータベースからの投稿です',
      createdAt: new Date().toISOString()
    },
    {
      id: 'post2',
      userId: 'user2',
      title: 'テスト投稿2',
      content: 'プロトタイプ用の仮データです',
      createdAt: new Date().toISOString()
    }
  ] as Post[]
});

// データベースの初期化チェック
export const isDbInitialized = (): boolean => {
  if (typeof window === 'undefined') return false;
  return localStorage.getItem(DB_INITIALIZED_KEY) === 'true';
};

// データベースの初期化
export const initializeDb = (): void => {
  if (typeof window === 'undefined') return;

  const initialData = getInitialData();
  localStorage.setItem(DB_KEY, JSON.stringify(initialData));
  localStorage.setItem(DB_INITIALIZED_KEY, 'true');
  console.log('仮データベースを初期化しました');
};

// データベースのリセット（再初期化）
export const resetDb = (): void => {
  if (typeof window === 'undefined') return;

  localStorage.removeItem(DB_INITIALIZED_KEY);
  initializeDb();
};

// データの取得
export const getDbData = () => {
  if (typeof window === 'undefined') return getInitialData();

  const data = localStorage.getItem(DB_KEY);
  return data ? JSON.parse(data) : getInitialData();
};

// ユーザー一覧の取得
export const getUsers = (): User[] => {
  const db = getDbData();
  return db.users || [];
};

// 投稿一覧の取得
export const getPosts = (): Post[] => {
  const db = getDbData();
  return db.posts || [];
};

// ユーザーIDから投稿を取得
export const getPostsByUserId = (userId: string): Post[] => {
  const posts = getPosts();
  return posts.filter(post => post.userId === userId);
};

// 新規投稿の追加
export const addPost = (post: Omit<Post, 'id' | 'createdAt'>): Post => {
  const db = getDbData();
  const newPost: Post = {
    ...post,
    id: `post${Date.now()}`,
    createdAt: new Date().toISOString()
  };

  db.posts.push(newPost);
  localStorage.setItem(DB_KEY, JSON.stringify(db));

  return newPost;
};
