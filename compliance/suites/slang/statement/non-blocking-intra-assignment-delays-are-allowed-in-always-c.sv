
module M;
    logic a,b;
    always_comb
        a <= #1ns b;
endmodule
