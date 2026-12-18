// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 6
module m;
  localparam type S = struct packed { S q; logic r; };
endmodule
