// lrm: 35.5.6 35.5
// expect: pass
// Imported subroutine formals may be the types the DPI maps to C: integer
// atoms, real, string, chandle, packed and unpacked arrays.
module m;
  import "DPI-C" function void f1(input byte b, shortint s, int i, longint l);
  import "DPI-C" function void f2(input real r, shortreal sr, string s, chandle h);
  import "DPI-C" function void f3(input bit [7:0] v, input logic [3:0] w, output int a [4]);
endmodule
