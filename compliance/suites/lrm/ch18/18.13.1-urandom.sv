// lrm: 18.13.1 18.13
// expect: pass
// $urandom returns an unsigned 32-bit random number; a seed may be given.
module m;
  class C; function int r(); return $urandom; endfunction endclass
  initial begin
    int unsigned u;
    u = $urandom;
    u = $urandom(42);
  end
endmodule
