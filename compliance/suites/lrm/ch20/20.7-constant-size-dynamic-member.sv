// lrm: 20.7 6.24.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  typedef struct { int values[]; } agg_t;
  agg_t aggregates[7];
  localparam int N = $size(aggregates);
endmodule
