// lrm: 13.4.3 8.25 20.6.2
// expect: pass
// However often a constant function asks for the size of one type, it is the
// same type: nothing here is recursive.
module m;
  class W #(int w = 1);
    typedef logic [w - 1 : 0] A;
  endclass
  class P #(int n = 1);
    static function int single();
      int s;
      s = 0;
      for (int k = 0; k < n; k++) s += $bits(W#(8)::A);
      return s;
    endfunction
    static function int nested();
      int s;
      s = 0;
      for (int r = 0; r < 257; r++)
        for (int c = 0; c < 257; c++) s += $bits(W#(8)::A);
      return s;
    endfunction
    localparam int F = single();
    localparam int G = nested();
  endclass
  localparam int X = P#(70000)::F;
  localparam int Y = P#(1)::G;
  if (X != 560000) $error("70000 times 8 bits");
  if (Y != 528392) $error("257 times 257 times 8 bits");
endmodule
