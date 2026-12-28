// lrm: 18.4.2
// expect: pass
class c #(type T = real);
  randc T x;
endclass
module m;
  c #(bit [3:0]) h = new;
endmodule
