
module Test;
    typedef struct {
        int a;
        int b;
    } pair_t;

    pair_t p;

    function automatic void report_ref(ref int val);
        $display("REF: %0d", val);
    endfunction

    initial begin
        p.b = 20;
        assert #0 (0) else report_ref(p.b);
    end
endmodule
