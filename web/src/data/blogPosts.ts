import rawBlogPosts from './blogPosts.json'

export interface BlogPost {
  slug: string
  title: string
  category: string
  description: string
  minutes: number
  content: string[]
}

export const blogPosts = rawBlogPosts as BlogPost[]
