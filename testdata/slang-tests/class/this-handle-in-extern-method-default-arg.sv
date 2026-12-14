
class A;
    int a = 1;
    extern function void disp(int x = this.a);
endclass

function void A::disp(int x = this.a);
    $display("x = %0d", x);
endfunction

module test;
    initial begin
        automatic A a = new();
        a.disp();
    end
endmodule
