import { create } from 'zustand'

interface KnowledgeMap {
  id: string
  name: string
}

interface Track {
  id: string
  name: string
  enrolled: boolean
}

interface DomainState {
  activeMap: KnowledgeMap | null
  enrolledTracks: Track[]
  setActiveMap: (map: KnowledgeMap | null) => void
  setEnrolledTracks: (tracks: Track[]) => void
  toggleEnrollment: (trackId: string) => void
}

export const useDomainStore = create<DomainState>((set) => ({
  activeMap: null,
  enrolledTracks: [],
  setActiveMap: (map) => set({ activeMap: map }),
  setEnrolledTracks: (tracks) => set({ enrolledTracks: tracks }),
  toggleEnrollment: (trackId) =>
    set((s) => ({
      enrolledTracks: s.enrolledTracks.map((t) =>
        t.id === trackId ? { ...t, enrolled: !t.enrolled } : t,
      ),
    })),
}))
