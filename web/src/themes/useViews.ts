import type { ReactNode } from 'react'
import type { Browsing } from '../domain/browse.ts'
import type { Look, Piece } from '../domain/types.ts'
import { useTheme } from '../hooks/useTheme.ts'
import * as light from './light-dark/index.ts'
import * as rose from './rose/index.ts'

// Views is what each look of the site draws. The pages choose what to show.
export type Views = {
  ClosetView: (props: { browsing: Browsing }) => ReactNode
  PieceView: (props: { piece: Piece }) => ReactNode
  LookView: (props: { look: Look }) => ReactNode
  FormView: (props: { children: ReactNode }) => ReactNode
  MessageView: (props: { title: string; children?: ReactNode; action?: ReactNode }) => ReactNode
}

export const useViews = (): Views => (useTheme() === 'rose' ? rose : light)
