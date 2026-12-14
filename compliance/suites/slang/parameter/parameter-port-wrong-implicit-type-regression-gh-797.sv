
module dut #(
    parameter bit P1,
    parameter bit P2
);
endmodule

module top #(
   parameter bit [3:1]
       P1 = {3{1'b1}},
       P2 = {3{1'b1}}
);
    for (genvar p=1; p<4; p++) begin: gen_loop
        dut #(.P1 (P1[p]), .P2 (P2[p])) dut_i();
    end
endmodule
