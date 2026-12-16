// lrm: 29.3
// expect: pass
// A primitive may list its ports as (.*), the declarations in its body then
// give them (udp_declaration in Annex A.5.1) once an extern declaration has
// named it (23.5).
extern primitive p1(o, a, b);
extern primitive p2(q, d, clk);

primitive p1(.*);
  output o;
  input a, b;
  table
    0 0 : 0;
    1 1 : 1;
  endtable
endprimitive

primitive p2(.*);
  output reg q;
  input d, clk;
  table
    ? (01) : ? : 1;
    ? (10) : ? : 0;
  endtable
endprimitive

module m;
  wire w, x, y;
  p1 u1(w, x, y);
endmodule
