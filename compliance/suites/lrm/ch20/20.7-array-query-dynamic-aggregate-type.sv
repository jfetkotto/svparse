// lrm: 20.7 6.24.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct { int entries[$]; } agg_t;
  typedef agg_t arr_t[4];
  initial $display("%d", $size(arr_t));
endmodule
