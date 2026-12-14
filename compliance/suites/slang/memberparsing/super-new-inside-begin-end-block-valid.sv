
class A;
    function new;
    endfunction
endclass

class B extends A;
    function new;
        begin
            super.new();
        end
    endfunction
endclass
