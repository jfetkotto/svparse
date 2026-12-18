// lrm: 6.25 8.25
// expect: pass
module m;
  class Box #(type T = int, int N = 4);
    T data [N];
  endclass
  typedef Box #(byte, 8) b8_t;
  Box #() a;
  Box #(logic [3:0]) b;
  b8_t c;
  initial begin
    a = new; b = new; c = new;
    a.data[3] = 1;
    c.data[7] = 8'sd5;
  end
endmodule
