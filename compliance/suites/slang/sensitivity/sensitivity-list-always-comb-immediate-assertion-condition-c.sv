
module m;
    logic b, c, e, disable_error;
    logic a;
    always_comb begin
        a = b & c;
        A1: assert (a != e) else if (!disable_error) $error("failed");
    end
endmodule
