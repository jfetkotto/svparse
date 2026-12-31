// lrm: 20.7 6.24.3
// expect: error
// kind: semantic
// error-line: 9
module m;
  typedef struct { int values[$]; } inner_t;
  typedef struct { inner_t nested[2]; } outer_t;
  outer_t aggregates[7];
  localparam int N = $dimensions(aggregates);
endmodule
