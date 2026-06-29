const { Pool, types } = require("pg");
const { env } = require("./env");

// Postgres DATE columns (oid 1082) have no time-of-day or timezone.
// pg's default parser still builds a JS Date at local midnight, which
// later gets serialized to UTC and can shift to the previous calendar
// day on servers east of UTC. Keep these as plain 'YYYY-MM-DD' strings.
types.setTypeParser(1082, (val) => val);

const db = new Pool({
  connectionString: env.DATABASE_URL,
});

module.exports = { db };
