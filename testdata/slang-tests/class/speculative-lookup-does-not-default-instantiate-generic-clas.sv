
class A #(type T = event);
    local T bar = 1;
endclass

module m;
    initial begin
        A#(int) a;
    end
endmodule
