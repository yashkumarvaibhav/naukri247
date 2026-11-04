package tech.naukri247.api.entity;

import jakarta.persistence.AttributeConverter;
import jakarta.persistence.Converter;

import java.sql.Array;

/**
 * JPA AttributeConverter that maps Java {@code String[]} ↔ PostgreSQL {@code text[]}.
 * <p>
 * On read Hibernate hands us a {@link java.sql.Array} (or sometimes already a
 * {@code String[]} depending on driver version); on write we return the raw
 * {@code String[]} — the PostgreSQL JDBC driver serialises it as a
 * {@code "{a,b,c}"} literal automatically when the column type is {@code text[]}.
 */
@Converter(autoApply = false)
public class StringArrayConverter implements AttributeConverter<String[], Object> {

    @Override
    public Object convertToDatabaseColumn(String[] attribute) {
        // Return as-is; Hibernate + pgJDBC handle String[] → text[] natively
        return attribute;
    }

    @Override
    public String[] convertToEntityAttribute(Object dbData) {
        if (dbData == null) {
            return null;
        }
        if (dbData instanceof String[] arr) {
            return arr;
        }
        if (dbData instanceof Array sqlArray) {
            try {
                Object underlying = sqlArray.getArray();
                if (underlying instanceof String[] arr) {
                    return arr;
                }
                // Fallback: cast Object[] elements to String
                Object[] objArr = (Object[]) underlying;
                String[] result = new String[objArr.length];
                for (int i = 0; i < objArr.length; i++) {
                    result[i] = objArr[i] == null ? null : objArr[i].toString();
                }
                return result;
            } catch (Exception e) {
                throw new IllegalStateException("Failed to convert SQL Array to String[]", e);
            }
        }
        throw new IllegalStateException(
                "Unexpected database type for text[] column: " + dbData.getClass().getName());
    }
}
