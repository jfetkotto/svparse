
package p;
    parameter int value = 2;
endpackage

parameter int value = 1;

module child(input int value);
endmodule

module top;
    child c1(.value);
    child c2(.*);
    import p::*;
    child c3(.value);
    child c4(.*);
endmodule
