
module m;
    logic a, b, c;

    always_comb begin
        c = a || !a;
        c = !a && a;

        // None of these warn.
        c = a || !b;
        c = $random || !$random;
    end
endmodule
