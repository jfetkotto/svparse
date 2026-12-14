
module m;
    real r;
    initial if (r) begin end

    int i;
    initial if (i + 2) begin end
    initial if (i || r) begin end

    // These don't warn
    initial if (i >>> 2) begin end
    initial if (i & 2) begin end
    initial if (i ^ 2) begin end
endmodule

class C;
    int a;
    constraint c {
        if (a) {}
    }
endclass
