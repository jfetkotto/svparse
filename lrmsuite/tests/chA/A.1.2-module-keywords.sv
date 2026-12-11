// lrm: A.1.2
// expect: pass
module a; endmodule
macromodule b; endmodule
module automatic c; endmodule
module static d; endmodule
interface i1; endinterface
program p1; endprogram
primitive u (output y, input a); table 0 : 1; endtable endprimitive
package pk; endpackage
checker ck; endchecker
config cf; design a; endconfig
