// lrm: G.3
// expect: error
// kind: semantic
// error-line: 5
module m; semaphore s; initial s.acquire(); endmodule
