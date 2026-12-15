
class A;
    function new;
    endfunction
endclass

class B extends A;
    function new;
        begin
            $display("Test");
            super.new();
        end
    endfunction
endclass
