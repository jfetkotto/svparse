
interface intf;
    logic clk;
    logic a;

    clocking cb @(posedge clk);
        default input #1step;
        input a;
    endclocking
endinterface

module top;
    for (genvar i = 0; i < 4; i++) begin: gen_1
    end

    intf inst();
endmodule

module top2;
    localparam bit A = 1'b1;
    localparam bit B = 1'b1;

    if (A) begin
        if (B) begin
            always_comb begin
            end
        end
    end

endmodule

class C;
    rand int a;
    rand int b;

    covergroup CG;
        cp_a: coverpoint a;
        cp_b: coverpoint b;
        cx_ab: cross cp_a, cp_b;
    endgroup
endclass
