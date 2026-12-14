
module m;
    module n;
    endmodule
endmodule

package p;
endpackage

primitive p2 (output reg a = 1'bx, input b, input c);
    table 00:0:0; endtable
endprimitive
