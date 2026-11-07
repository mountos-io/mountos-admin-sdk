export class MountOSError extends Error {
  readonly status: number
  readonly errorCode?: number

  constructor(message: string, status: number, errorCode?: number) {
    super(message)
    this.name = 'MountOSError'
    this.status = status
    this.errorCode = errorCode
  }
}

const diskAttachedMessage = 'attached to a session'

/**
 * True when err is the refusal of a disk operation because the disk is
 * attached to a session. The caller can detach the disk and try again later.
 */
export function isDiskAttached(err: unknown): boolean {
  return err instanceof MountOSError && err.status === 409 && err.message.includes(diskAttachedMessage)
}
