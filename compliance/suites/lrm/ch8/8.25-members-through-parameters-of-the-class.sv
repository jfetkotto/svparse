// lrm: 8.25 8.23
// expect: pass
// What a specialization names through its parameters is that of the values it
// has: a class parameter or local parameter is a constant (8.23), and the class
// it is of is the combination of the generic class with those values (8.25).
module m;
  class A #(int n = 1);
    localparam int V = n + 100;
    typedef logic [n - 1 : 0] T;
    T v;
    typedef enum logic [n + 3 : 0] {E0 = n, E1} en;
    static function T f(T a);
      return a;
    endfunction
    class In;
      localparam int I = n + 1000;
    endclass
  endclass
  class B #(int n = 1);
    localparam int U = A#(n)::V;
    localparam int E = A#(n)::E1;
    localparam int I = A#(n)::In::I;
    typedef A#(n)::T T;
    typedef A#(n) H;
    static A#(n) h;
    localparam int S = $bits(h.v);
    localparam int F = $bits(H::f(0));
  endclass
  if (B#(5)::U != 105) $error("U is 105");
  if (B#()::U != 101) $error("U is 101 by default");
  if (B#(5)::E != 6) $error("E1 is 6");
  if (B#(5)::I != 1005) $error("I is 1005");
  if ($bits(B#(5)::T) != 5) $error("T has 5 bits");
  if (B#(5)::S != 5) $error("h.v has 5 bits");
  if (B#(5)::F != 5) $error("f returns 5 bits");
endmodule
