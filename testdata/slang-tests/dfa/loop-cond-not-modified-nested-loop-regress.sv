
class C;
    function void f();
        logic [7:0][3:0] a;

        for (int i = 0; i < 8; i++) begin
            for (int unsigned j = 0; j < a[i]; j++) begin
            end
        end
    endfunction
endclass

module m;
    initial begin
        for (int i = 0; i < 10; i = i + 1) begin
        end
    end
endmodule
