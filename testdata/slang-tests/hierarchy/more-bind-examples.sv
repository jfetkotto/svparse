
module Top();
    Child child1();
    Child child2();
    bind Child Sub #(1)instFoo();
endmodule

module Child();
endmodule

module Sub();
    parameter P = 0;
endmodule

module Top2();
    Child child1();
    Child child2();
    bind Top2.child1 Sub #(1)inst();
    bind Top2.child2 Sub #(2)inst();
endmodule

module unit;
endmodule

module dut;
    for (genvar i = 0; i < 16; i++) begin: units
        unit unit();
    end
endmodule

interface tb;
    wire w;
endinterface

module top;
    dut dut();
    for (genvar i = 0; i < 16; i++) begin
        bind dut.units[i].unit tb tb();
    end

    assign dut.units[2].unit.tb.w = 1;
endmodule
