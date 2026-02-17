use async_trait::async_trait;
use sqlx::PgPool;
use uuid::Uuid;

use crate::{
    domain::{
        repositories::UserRepository,
        user::{Role, User},
    },
    errors::{AppError, AppResult},
};

#[derive(Debug, Clone)]
pub struct PostgresUserRepository {
    pool: PgPool,
}

impl PostgresUserRepository {
    pub fn new(pool: PgPool) -> Self {
        Self { pool }
    }

    fn parse_role(raw: &str) -> AppResult<Role> {
        Role::from_str(raw).ok_or_else(|| AppError::Internal(format!("invalid role in db: {raw}")))
    }
}

#[async_trait]
impl UserRepository for PostgresUserRepository {
    async fn create_user(&self, email: &str, password_hash: &str, role: Role) -> AppResult<User> {
        let rec = sqlx::query!(
            r#"
            INSERT INTO users (id, email, password_hash, role)
            VALUES ($1, $2, $3, $4)
            RETURNING id, email, password_hash, role, created_at
            "#,
            Uuid::new_v4(),
            email,
            password_hash,
            role.as_str(),
        )
        .fetch_one(&self.pool)
        .await?;

        Ok(User {
            id: rec.id,
            email: rec.email,
            password_hash: rec.password_hash,
            role: Self::parse_role(&rec.role)?,
            created_at: rec.created_at,
        })
    }

    async fn find_by_email(&self, email: &str) -> AppResult<Option<User>> {
        let rec = sqlx::query!(
            r#"
            SELECT id, email, password_hash, role, created_at
            FROM users
            WHERE email = $1
            "#,
            email
        )
        .fetch_optional(&self.pool)
        .await?;

        match rec {
            Some(value) => Ok(Some(User {
                id: value.id,
                email: value.email,
                password_hash: value.password_hash,
                role: Self::parse_role(&value.role)?,
                created_at: value.created_at,
            })),
            None => Ok(None),
        }
    }

    async fn find_by_id(&self, user_id: Uuid) -> AppResult<Option<User>> {
        let rec = sqlx::query!(
            r#"
            SELECT id, email, password_hash, role, created_at
            FROM users
            WHERE id = $1
            "#,
            user_id
        )
        .fetch_optional(&self.pool)
        .await?;

        match rec {
            Some(value) => Ok(Some(User {
                id: value.id,
                email: value.email,
                password_hash: value.password_hash,
                role: Self::parse_role(&value.role)?,
                created_at: value.created_at,
            })),
            None => Ok(None),
        }
    }

    async fn list_users(&self) -> AppResult<Vec<User>> {
        let records = sqlx::query!(
            r#"
            SELECT id, email, password_hash, role, created_at
            FROM users
            ORDER BY created_at DESC
            "#
        )
        .fetch_all(&self.pool)
        .await?;

        records
            .into_iter()
            .map(|rec| {
                Ok(User {
                    id: rec.id,
                    email: rec.email,
                    password_hash: rec.password_hash,
                    role: Self::parse_role(&rec.role)?,
                    created_at: rec.created_at,
                })
            })
            .collect()
    }
}
