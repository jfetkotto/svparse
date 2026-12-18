
package p; endpackage
extern module m (input a);
module m #(parameter Q = 2) (.*);
endmodule

extern module n (input a);
module n import p::*; (.*);
endmodule
