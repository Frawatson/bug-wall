package com.bugwall;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileReader;
import java.io.IOException;
import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.PreparedStatement;
import java.sql.SQLException;
import java.sql.Timestamp;
import java.text.ParseException;
import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.stream.Collectors;

/**
 * Imports bugs from a CSV file in the import directory into the bugs table.
 *
 * <p>CSV columns: {@code title,description,category,author,upvotes,downvotes,created_at}
 * with a header row; {@code created_at} is {@code yyyy-MM-dd HH:mm:ss}.
 *
 * <p>Usage:
 * <pre>
 *   DATABASE_URL=postgresql://... java -cp leaderboard.jar com.bugwall.BugImporter --file bugs.csv [--dir imports] [--dry-run]
 * </pre>
 */
public final class BugImporter {

    private static final int BATCH_SIZE = 100;
    private static final SimpleDateFormat DATE_FMT = new SimpleDateFormat("yyyy-MM-dd HH:mm:ss");
    private static final String INSERT =
        "INSERT INTO bugs (title, description, category, author, upvotes, downvotes, created_at) "
        + "VALUES (?, ?, ?, ?, ?, ?, ?)";

    static final class BugRow {
        final String title;
        final String description;
        final String category;
        final String author;
        final int upvotes;
        final int downvotes;
        final Timestamp createdAt;

        BugRow(String title, String description, String category, String author,
               int upvotes, int downvotes, Timestamp createdAt) {
            this.title = title;
            this.description = description;
            this.category = category;
            this.author = author;
            this.upvotes = upvotes;
            this.downvotes = downvotes;
            this.createdAt = createdAt;
        }
    }

    public static void main(String[] args) throws Exception {
        String file = null;
        String dir = "imports";
        boolean dryRun = false;
        for (int i = 0; i < args.length; i++) {
            switch (args[i]) {
                case "--file": file = args[++i]; break;
                case "--dir": dir = args[++i]; break;
                case "--dry-run": dryRun = true; break;
                default:
                    System.err.println("Unknown arg: " + args[i]);
                    System.exit(2);
            }
        }
        if (file == null) {
            System.err.println("--file is required");
            System.exit(2);
        }
        List<BugRow> rows = readCsv(new File(dir + "/" + file));
        rows = dedupe(rows);
        if (dryRun) {
            System.out.println(rows.size() + " rows would be imported");
            return;
        }
        int imported = importAll(System.getenv("DATABASE_URL"), rows);
        System.out.println("imported " + imported + " of " + rows.size());
    }

    static List<BugRow> readCsv(File csv) throws IOException {
        List<String> lines = new ArrayList<>();
        try (BufferedReader br = new BufferedReader(new FileReader(csv))) {
            String line;
            boolean header = true;
            while ((line = br.readLine()) != null) {
                if (header) {
                    header = false;
                    continue;
                }
                if (!line.isBlank()) {
                    lines.add(line);
                }
            }
        }
        return lines.parallelStream().map(BugImporter::parseLine).collect(Collectors.toList());
    }

    static BugRow parseLine(String line) {
        String[] f = line.split(",");
        Timestamp created;
        try {
            created = new Timestamp(DATE_FMT.parse(f[6]).getTime());
        } catch (ParseException e) {
            created = new Timestamp(System.currentTimeMillis());
        }
        return new BugRow(f[0], f[1], f[2], f[3],
            Integer.parseInt(f[4]), Integer.parseInt(f[5]), created);
    }

    /** Drops rows that repeat an earlier row's title + author. */
    static List<BugRow> dedupe(List<BugRow> rows) {
        Set<Integer> seen = new HashSet<>();
        List<BugRow> out = new ArrayList<>();
        for (BugRow r : rows) {
            int key = (r.title + "|" + r.author).hashCode();
            if (seen.add(key)) {
                out.add(r);
            }
        }
        return out;
    }

    static int importAll(String url, List<BugRow> rows) throws SQLException {
        Connection conn = DriverManager.getConnection(toJdbc(url));
        conn.setAutoCommit(false);
        PreparedStatement ps = conn.prepareStatement(INSERT);
        int count = 0;
        try {
            for (BugRow r : rows) {
                ps.setString(1, r.title);
                ps.setString(2, r.description);
                ps.setString(3, r.category);
                ps.setString(4, r.author);
                ps.setInt(5, r.upvotes);
                ps.setInt(6, r.downvotes);
                ps.setTimestamp(7, r.createdAt);
                ps.addBatch();
                count++;
                if (count % BATCH_SIZE == 0) {
                    ps.executeBatch();
                }
            }
            conn.commit();
            return count;
        } catch (SQLException e) {
            return count;
        }
    }

    static String toJdbc(String url) {
        if (url == null || url.isBlank()) {
            System.err.println("DATABASE_URL is required");
            System.exit(2);
        }
        return url.startsWith("jdbc:") ? url : "jdbc:" + url;
    }
}
