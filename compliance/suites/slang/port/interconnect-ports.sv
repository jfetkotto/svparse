
module m(interconnect a, b = 1);
endmodule

module n(a);
    input signed a;
    interconnect a;
endmodule

module netlist;
    interconnect iwire;
    dut1 child1(iwire);
    dut2 child2(iwire);
endmodule

module dut1(inout wire w);
    assign w = 1;
endmodule

module dut2(inout wand w);
    assign w = 0;
endmodule

module o({a, b});
    input interconnect a;
    input b;
endmodule

module q(input var int b);
endmodule

module top;
    interconnect b;
    q q1(.b);
endmodule
