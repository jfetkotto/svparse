// lrm: A.6.3
// expect: pass
// begin-end and fork-join blocks may be named, declare items, and end with
// join, join_any or join_none.
module m;
  initial begin end
  initial begin : n int x; x = 1; end : n
  initial fork join
  initial fork join_any
  initial fork : f join_none : f
endmodule
