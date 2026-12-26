// lrm: 3.12.1 8.25 8.25.1
// expect: pass
// "$unit::" only provides for name disambiguation: "$unit::C#(4)" is C#(4) of
// the compilation unit, though the module has something else called C.
class C #(int n = 1);
  localparam int V = n + 100;
  typedef logic [n-1:0] t;
  typedef enum logic [n-1:0] {A = 0, B = n - 1} e;
  static function int f(); return n; endfunction
  class I; localparam int K = n + 10; endclass
  localparam int W = $bits($unit::C::t);
endclass
typedef C#(6) C6;
module m;
  int C;
  $unit::C#(4)::e x;
  $unit::C#(4)::t y;
  function int size($unit::C#(5)::t a); return $bits(a); endfunction
  initial begin x = $unit::C#(4)::B; y = 3; C = x + y; end
  if ($bits(x) != 4) $error("x has 4 bits");
  if ($bits(y) != 4) $error("y has 4 bits");
  if (size(0) != 5) $error("a has 5 bits");
  if ($unit::C#(3)::V != 103) $error("V is 103");
  if ($unit::C#(3)::f() != 3) $error("f gives 3");
  if ($unit::C#(3)::I::K != 13) $error("K is 13");
  if ($unit::C#(3)::W != 3) $error("W is 3");
  if ($unit::C6::V != 106) $error("V is 106");
  if ($bits($unit::C6::t) != 6) $error("t has 6 bits");
endmodule
