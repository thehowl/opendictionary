import type { Route } from "./+types/home";
import { useState } from "react";

export function meta({}: Route.MetaArgs) {
  return [
    { title: "OpenDictionary" },
    { name: "description", content: "Search the OpenDictionary" },
  ];
}

type SearchResult = {
  id: number;
  word: string;
  definition: string;
};

export default function Home() {
  const [search, setSearch] = useState("");
  const [searchResults, setSearchResults] = useState<SearchResult[]>([]);
  const [loading, setLoading] = useState(false);

  const onSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (!search.trim()) {
      setSearchResults([]);
      return;
    }
    setLoading(true);
    try {
      const res = await fetch(
        `http://localhost:8123/search?query=${encodeURIComponent(search)}`,
      );
      const data = await res.json();
      setSearchResults(data);
    } catch (err) {
      // In a real app you'd surface the error to the user
      setSearchResults([]);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-gray-900 flex items-center justify-center p-6">
      <main className="w-full max-w-lg">
        <div className="bg-white dark:bg-gray-800 shadow-md dark:shadow-lg rounded-xl p-8">
          <h1 className="text-2xl font-semibold text-gray-800 dark:text-gray-100 mb-6 text-center">
            OpenDictionary
          </h1>

          <form onSubmit={onSubmit} className="mb-6">
            <label htmlFor="search" className="sr-only">
              Search
            </label>
            <input
              id="search"
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Search for a word..."
              className="w-full text-lg md:text-xl px-4 py-3 border border-gray-300 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-indigo-400 dark:focus:ring-indigo-300 focus:border-indigo-500 transition"
            />
            <div className="mt-3 flex justify-end">
              <button
                type="submit"
                className="inline-flex items-center px-4 py-2 bg-indigo-600 dark:bg-indigo-500 text-white rounded-md hover:bg-indigo-700 dark:hover:bg-indigo-600 disabled:opacity-50"
                disabled={loading}
              >
                {loading ? "Searching…" : "Search"}
              </button>
            </div>
          </form>

          <section>
            {searchResults.length === 0 ? (
              <p className="text-center text-gray-500 dark:text-gray-400">
                {loading ? "Searching..." : "No results yet."}
              </p>
            ) : (
              <ul className="space-y-3">
                {searchResults.map((result) => (
                  <li
                    key={result.id}
                    className="p-4 rounded-md border border-gray-100 dark:border-gray-700 bg-gray-50 dark:bg-gray-800"
                  >
                    <div className="font-medium text-gray-800 dark:text-gray-100">
                      {result.word}
                    </div>
                    <div className="text-sm text-gray-600 dark:text-gray-300 mt-1">
                      {result.definition}
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </section>
        </div>
      </main>
    </div>
  );
}
