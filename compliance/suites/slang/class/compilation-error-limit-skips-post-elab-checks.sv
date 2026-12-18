
class test_class#(PARA=1);
    function new();
    endfunction:new
    extern function void extern_f();
endclass

function void test_class::extern_f();
endfunction:extern_f

module top;
    initial begin
        // total 20 errors, and all of them are "use of undeclared identifier 'a'"
        a = 1; a = 1; a = 1; a = 1; a = 1;
        a = 1; a = 1; a = 1; a = 1; a = 1;
        a = 1; a = 1; a = 1; a = 1; a = 1;
        a = 1; a = 1; a = 1; a = 1; a = 1;
    end
endmodule
