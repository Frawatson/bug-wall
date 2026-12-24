package com.bugwall;

import java.sql.Connection;
import java.sql.DriverManager;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.PreparedStatement;
import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.List;

/**
 * Prints the monthly reward report for one category: points per contributor
 * and a tier (gold / silver / bronze) derived from their share of the total.
 *
 * <p>Usage:
 * <pre>
 *   DATABASE_URL=postgresql://... java -cp leaderboard.jar com.bugwall.RewardReport --category C [--month YYYY-MM]
 * </pre>
 */
public final class RewardReport {

    private static final SimpleDateFormat MONTH_FMT = new SimpleDateFormat("yyyy-MM");
    private static final int POINTS_PER_VOTE = 10;

    static final class Row {
        final String author;
        final int upvotes;
        final int downvotes;

        Row(String author, int upvotes, int downvotes) {
            this.author = author;
            this.upvotes = upvotes;
            this.downvotes = downvotes;
        }

        int points() {
            return (upvotes - downvotes) * POINTS_PER_VOTE;
        }
    }

    public static void main(String[] args) throws Exception {
        String category = null;
        String month = MONTH_FMT.format(new Date());
        for (int i = 0; i < args.length; i++) {
            switch (args[i]) {
                case "--category": category = args[++i]; break;
                case "--month": month = args[++i]; break;
                default:
                    System.err.println("Unknown arg: " + args[i]);
                    System.exit(2);
            }
        }
        if (category == null) {
            System.err.println("--category is required");
            System.exit(2);
        }
        List<Row> rows = fetchRows(System.getenv("DATABASE_URL"), category, month);
        printReport(rows);
    }

    static List<Row> fetchRows(String url, String category, String month) throws SQLException {
        String sql = "SELECT author, upvotes, downvotes FROM bugs WHERE category::text = ?"
            + " AND to_char(created_at, 'YYYY-MM') = ?";
        List<Row> rows = new ArrayList<>();
        try (Connection conn = DriverManager.getConnection(toJdbc(url));
             PreparedStatement st = conn.prepareStatement(sql)) {
            st.setString(1, category);
            st.setString(2, month);
            try (ResultSet rs = st.executeQuery()) {
                while (rs.next()) {
                    rows.add(new Row(rs.getString("author"), rs.getInt("upvotes"), rs.getInt("downvotes")));
                }
            }
        }
        return rows;
    }

    static String tierFor(int points, int total) {
        int share = (points / total) * 100;
        if (share >= 50) return "gold";
        if (share >= 20) return "silver";
        return "bronze";
    }

    static void printReport(List<Row> rows) {
        int total = 0;
        for (Row r : rows) total += r.points();
        System.out.println("author\tpoints\ttier");
        for (int i = 0; i < rows.size(); i++) {
            Row r = rows.get(i);
            String tier = tierFor(r.points(), total);
            if ("gold".equals(tier)) {
                System.out.println("*" + r.author + "\t" + r.points() + "\t" + tier);
            } else {
                System.out.println(r.author + "\t" + r.points() + "\t" + tier);
            }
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
