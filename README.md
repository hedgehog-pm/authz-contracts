# authz-contracts

Генерация Go-контрактов из схемы SpiceDB использует [spicedb-gen](https://github.com/authzed/spicedb-clients-prototype). Из корня репозитория:

```sh
git clone https://github.com/authzed/spicedb-clients-prototype.git ../spicedb-clients-prototype
git -C ../spicedb-clients-prototype checkout f6c9ae0a56f091076c342b558b21b1e13c270071
go mod tidy
make generate
go mod tidy
```

Пока прототип не опубликован как Go-модуль, используется локальный checkout. При подключении контрактов в другом модуле потребуются такие же `replace` для runtime и proto.
