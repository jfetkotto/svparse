// lrm: 23.4 6.20.3
// expect: pass
// What is declared in the outer module follows the parameters of the instance.
module outer #(parameter int N = 1, parameter type T = logic, parameter int M = 1) ();
  typedef logic [N-1:0] vec;
  typedef enum {A = N, B} en;
  function automatic int add(int x); return x + N; endfunction
  class box; localparam int K = N; endclass
  module inner;
    T t;
    if ($bits(vec) + M != 5) $error("a typedef");
    if ($bits(T) + M != 5) $error("a type parameter");
    if ($bits(t) + M != 5) $error("a variable of the type parameter");
    if (B + M != 6) $error("an enum constant");
    if (add(1) + M != 6) $error("a function");
    if (box::K + M != 5) $error("a class");
  endmodule
  inner u ();
endmodule
module top;
  outer #(.N(2), .T(logic [1:0]), .M(3)) a ();
  outer #(.N(3), .T(logic [2:0]), .M(2)) b ();
endmodule
