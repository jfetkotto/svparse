
module m;
    logic a, y, tmp;
    function void compute(input logic x);
        tmp = x;
    endfunction
    always_comb begin
        compute(a);
        y = tmp;
    end
endmodule
