
module top(input logic clk, input logic clk2);
    default clocking cb @(posedge clk); endclocking

    interface ifc;
        initial ##1 $display("ifc");
    endinterface

    module inner;
        default clocking cb2 @(posedge clk2); endclocking
        initial ##1 $display("inner");

        module innermost;
            initial ##1 $display("innermost");
        endmodule
        innermost m();
    endmodule

    if (1) begin : g
        inner i();
    end
    ifc f();
endmodule
