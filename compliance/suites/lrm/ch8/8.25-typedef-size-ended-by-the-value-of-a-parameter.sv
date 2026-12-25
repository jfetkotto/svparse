// lrm: 8.25 11.3.5 13.4.3 26.3
// expect: pass
// The A of C#(3) needs that of C#(2), and so on to C#(0), whose operand that
// would need another is not evaluated. The defaults, which would go on for
// longer, are not used. A call may name a function declared after it (LRM
// 26.3), so each A is declared before the reference to it.
module m;
  class C #(int i = 5);
    typedef logic [((i <= 0) ? 0 : next()) : 0] A;
    static function int next();
      return $bits(C#(i - 1)::A);
    endfunction
  endclass
  class D #(int i = 5);
    typedef logic [(i > 0 && next() > 0) : 0] A;
    static function int next();
      return $bits(D#(i - 1)::A);
    endfunction
  endclass
  class E #(int i = 5);
    localparam int L = (i <= 0) ? 1 : next() + 1;
    typedef logic [L - 1 : 0] A;
    static function int next();
      return $bits(E#(i - 1)::A);
    endfunction
  endclass
  class F #(int i = 5);
    typedef logic [size() : 0] A;
    static function int size();
      return (i <= 0) ? 0 : $bits(F#(i - 1)::A);
    endfunction
  endclass
  C#(3)::A c;
  D#(3)::A d;
  E#(3)::A e;
  F#(3)::A f;
  if ($bits(c) != 4) $error("C#(3)::A has one bit more than C#(2)::A");
  if ($bits(d) != 2) $error("D#(3)::A has two bits");
  if ($bits(e) != 4) $error("E#(3)::A has one bit more than E#(2)::A");
  if ($bits(f) != 4) $error("F#(3)::A has one bit more than F#(2)::A");
endmodule
