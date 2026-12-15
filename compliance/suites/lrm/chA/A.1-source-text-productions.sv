// lrm: A.1
// expect: pass
timeunit 1ns;
timeprecision 1ps;
module m; endmodule
interface i; endinterface
program p; endprogram
package pk; endpackage
primitive u (output y, input a); table 0 : 1; endtable endprimitive
config c; design m; endconfig
class k; endclass
