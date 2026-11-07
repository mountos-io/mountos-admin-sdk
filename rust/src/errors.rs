//! Error type returned by all SDK operations.

/// An error from the mountOS Admin API or the transport beneath it.
#[derive(Debug, thiserror::Error)]
#[non_exhaustive]
pub enum Error {
    /// The API returned a non-success envelope (`status != "success"`).
    #[error("mountos: {message} (status={status}, code={error_code})")]
    Api {
        /// Human-readable message from the API.
        message: String,
        /// HTTP status code.
        status: u16,
        /// mountOS application error code (0 when absent).
        error_code: i64,
    },

    /// The HTTP request failed (connection, timeout, TLS, ...).
    #[error("mountos: http transport error: {0}")]
    Http(#[from] reqwest::Error),

    /// A request or response body could not be (de)serialized.
    #[error("mountos: serialization error: {0}")]
    Serde(#[from] serde_json::Error),

    /// The configured private key could not be parsed.
    #[error("mountos: invalid private key: {0}")]
    Key(String),
}

impl Error {
    /// True when the error is the refusal of a disk operation because the disk
    /// is attached to a session. The caller can detach the disk and try again
    /// later.
    pub fn is_disk_attached(&self) -> bool {
        matches!(self, Error::Api { status: 409, message, .. } if message.contains("attached to a session"))
    }
}
