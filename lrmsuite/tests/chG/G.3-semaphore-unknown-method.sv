// lrm: G.3
// expect: error
// kind: semantic
module m; semaphore s; initial s.acquire(); endmodule
