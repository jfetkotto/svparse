
package P;
    typedef bit [3:0] word_t;
endpackage

class C;
    typedef P::word_t word_t;
endclass

module Probe #(parameter type T = bit)(input T a);
endmodule

module Dut(input P::word_t a);
endmodule

module top(input P::word_t a);
    Dut dut(.a(a));
endmodule
