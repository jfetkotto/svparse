// lrm: 3.2 3.3 3.4 3.5 3.6 3.7 3.9 3.10
// expect: pass
module m; endmodule
program p; endprogram
interface i; endinterface
checker c; endchecker
primitive u (output y, input a); table 0 : 1; endtable endprimitive
package pk; endpackage
config cf; design m; endconfig
