package sqlserver_locks

import (
	"context"
	"database/sql"
	sqlserver_storage "github.com/storage-lock/go-sqlserver-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

var dsnStorageLockFactoryBeanFactory *storage_lock_factory.StorageLockFactoryBeanFactory[string, *sql.DB] = storage_lock_factory.NewStorageLockFactoryBeanFactory[string, *sql.DB]()

// newSqlServerStorageByDsn 指向 sqlserver_storage.NewSqlServerStorage，包级变量以便单测注入构造结果，
// 覆盖 GetOrInit initFunc 的分支（无真库环境无法走通真实构造）。
var newSqlServerStorageByDsn = sqlserver_storage.NewSqlServerStorage

func NewSqlServerLockByDsn(ctx context.Context, dsn string, lockId string) (*storage_lock.StorageLock, error) {
	factory, err := GetSqlServerLockFactoryByDsn(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return factory.CreateLock(lockId)
}

func NewSqlServerLockByDsnWithOptions(ctx context.Context, uri string, options *storage_lock.StorageLockOptions) (*storage_lock.StorageLock, error) {
	factory, err := GetSqlServerLockFactoryByDsn(ctx, uri)
	if err != nil {
		return nil, err
	}
	return factory.CreateLockWithOptions(options)
}

func GetSqlServerLockFactoryByDsn(ctx context.Context, uri string) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	return dsnStorageLockFactoryBeanFactory.GetOrInit(ctx, uri, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := sqlserver_storage.NewSqlServerConnectionManagerFromDsn(uri)
		options := sqlserver_storage.NewSqlServerStorageOptions().SetConnectionManager(connectionManager)
		if tp := currentTimeProvider(); tp != nil {
			options.SetTimeProvider(tp)
		}
		storage, err := newSqlServerStorageByDsn(ctx, options)
		if err != nil {
			return nil, err
		}
		factory := storage_lock_factory.NewStorageLockFactory(storage, options.ConnectionManager)
		return factory, nil
	})
}

// GetSqlServerLockFactoryByDsnWithStorageOptions 与 GetSqlServerLockFactoryByDsn 相同，可额外指定底层 Storage 的可选参数。
//
// 注意：工厂按 dsn 单例缓存，第一次初始化后这些参数不再生效；
// 想换时间源/表名请先 ShutdownAllFactories 再重建。
func GetSqlServerLockFactoryByDsnWithStorageOptions(ctx context.Context, uri string, options *sqlserver_storage.SqlServerStorageOptions) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
	if options == nil {
		options = sqlserver_storage.NewSqlServerStorageOptions()
	}
	return dsnStorageLockFactoryBeanFactory.GetOrInit(ctx, uri, func(ctx context.Context) (*storage_lock_factory.StorageLockFactory[*sql.DB], error) {
		connectionManager := sqlserver_storage.NewSqlServerConnectionManagerFromDsn(uri)
		options.SetConnectionManager(connectionManager)
		storage, err := sqlserver_storage.NewSqlServerStorage(ctx, options)
		if err != nil {
			return nil, err
		}
		return storage_lock_factory.NewStorageLockFactory[*sql.DB](storage, connectionManager), nil
	})
}

