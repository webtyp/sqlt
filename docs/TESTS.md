# Tests

| Test | Rule |
|---|---|
| `TestILike_IgnoresCase` | Inserts `Ana`, `ana maría`, `Bob` in a `name` column, `ILike("name","%AN%")` returns the first two. |
| [TestAutoIndex_SQLite](../tests/export_test.go) | Auto index: sq lite |
| [TestExportDDL_EmptyInput](../tests/export_test.go) | Export ddl: empty input |
| [TestExportDDL_FullSchema](../tests/export_test.go) | Export ddl: full schema |
| [TestILike_IgnoresCase](../tests/ilike_test.go) | I like: ignores case |
| [TestCompilerErrors](../tests/sqlt_test.go) | Compiler errors |
| [TestTranslateAddColumn](../tests/sqlt_test.go) | Translate add column |
| [TestTranslateCopyColumn](../tests/sqlt_test.go) | Translate copy column |
| [TestTranslateCopyColumn_MissingNameFails](../tests/sqlt_test.go) | Translate copy column: missing name fails |
| [TestTranslateCreateTable](../tests/sqlt_test.go) | Translate create table |
| [TestTranslateDelete](../tests/sqlt_test.go) | Translate delete |
| [TestTranslateDropColumn](../tests/sqlt_test.go) | Translate drop column |
| [TestTranslateDropTable](../tests/sqlt_test.go) | Translate drop table |
| [TestTranslateInsert](../tests/sqlt_test.go) | Translate insert |
| [TestTranslateNullConditions](../tests/sqlt_test.go) | Translate null conditions |
| [TestTranslateRenameColumn](../tests/sqlt_test.go) | Translate rename column |
| [TestTranslateSelect](../tests/sqlt_test.go) | Translate select |
| [TestTranslateSelectWhere](../tests/sqlt_test.go) | Translate select where |
| [TestTranslate_ReadWithoutColumnsIsRefused](../tests/sqlt_test.go) | Translate rejects ActionReadOne and ActionReadAll without Columns. |
| [TestTranslateUpdate](../tests/sqlt_test.go) | Translate update |
| [TestOnDelete_SQLite](../tests/translate_test.go) | On delete: sq lite |
| [TestVarchar_SQLite](../tests/translate_test.go) | Varchar: sq lite |

| [TestTranslateAggregateSelect](../tests/aggregate_test.go) | Compiles COUNT(*) and COALESCE(SUM(col), 0) with GROUP BY from storage.Query |
