// lrm: 8.25 6.20.1 6.20.3
// expect: pass
// "a parameter can depend on earlier parameters" (6.20.1), so its default in a
// specialization is worked out with the values of that specialization.
module m;
  class N #(int n = 4, int m = n * 2, type T = logic [m - 1 : 0]);
    T v;
  endclass
  class box #(type T = int);
  endclass
  class pair #(type K = int, type V = box#(K));
  endclass
  N#(8) x;
  N#(8, 16, logic [15:0]) y;
  pair#(byte) p;
  pair#(byte, box#(byte)) q;
  initial begin
    x = y;
    p = q;
  end
  if (N#(8)::m != 16) $error("m is 16");
  if ($bits(x.v) != 16) $error("T has 16 bits");
endmodule
