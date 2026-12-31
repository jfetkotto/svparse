// lrm: 20.7 6.24.3
// expect: pass
module m;
  typedef struct { int values[4]; } inner_t;
  typedef struct { inner_t nested[2]; } outer_t;
  outer_t fixed_data[7];
  localparam int N = $size(fixed_data);
  localparam int D = $unpacked_dimensions(fixed_data);
  if (N != 7 || D != 1) $error("the members do not add dimensions");

  typedef struct { int values[]; } variable_t;
  variable_t variable_data[7];
  // The suite checks acceptance. This assertion runs during simulation.
  initial assert ($size(variable_data) == 7);
endmodule
