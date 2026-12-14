
typedef bit word_t;

class C;
    typedef int word_t;
endclass

module Probe #(parameter type T = bit);
endmodule

module Dut;
    class C;
        typedef bit word_t;
    endclass
    class D;
        typedef bit word_t;
    endclass
endmodule

module top;
    Dut dut();
endmodule

bind Dut Probe #(.T(C::word_t)) mismatch();
bind top.dut Probe #(D::word_t) missing();
