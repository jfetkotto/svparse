
module a;
    parameter L = 0;
    if (L) begin    // warning here
    end else begin  // warning here
    end
endmodule

module top;
    for (genvar i = 0; i < 8; i++) begin   // warning here
        a a_inst();
    end
endmodule
