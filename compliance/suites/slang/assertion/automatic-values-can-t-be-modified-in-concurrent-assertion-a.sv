
class C; int x; endclass
module top;
    logic clk; logic [3:0] foo;
    task automatic t(output int o); o = 1; endtask
    always @(posedge clk) begin
        automatic C obj = new;
        static int s = 0;
        for (int i = 0; i < 2; i++) begin
            a1: assert property (foo[i]) else i = 3;
            a2: cover property (foo[i]) i++;
            a3: assume property (foo[i]) else t(i);

            a4: assert property (foo[i]) else begin int j; j = i; j++; end
            a5: assert property (foo[i]) else begin s = i; obj.x = i; end
            expect (foo[i]) i = 1; else i = 2;
        end
    end
endmodule
