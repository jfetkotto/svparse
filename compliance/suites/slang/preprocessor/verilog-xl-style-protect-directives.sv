
module top_design (a, b, c);
    bottom inst ();
    `protect
        initial $display("Hello");
    `endprotect
endmodule
