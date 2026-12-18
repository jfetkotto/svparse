
module clk_gate_and(
        input  logic clk_in,
        input  logic clk_en,
        output logic clk_out
    );

    specify
        specparam setup = 10;
        specparam hold = 10;

        $setup(posedge clk_in, clk_en, setup);
        $hold(posedge clk_in, clk_en, hold);
    endspecify
endmodule
