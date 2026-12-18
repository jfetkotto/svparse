
module m;
    function void vf(); endfunction
    int ua[2];
    initial begin
        for (int i = 0; vf(); i++) begin end
        for (int i = 0; ua; i++) begin end
        for (int i = 0; ua[0] != 0; i++) begin end
        for (int i = 0; ; i++) break;
    end
endmodule
