
class base;
    int n;
    function void f();
        n = 0;
    endfunction
endclass

class child #(type SUPER_CLASS=base) extends SUPER_CLASS;
    function void f();
        super.f();
        n = 3;
    endfunction
endclass

module top;
endmodule

class child2 #(type SUPER_CLASS=base) extends SUPER_CLASS;
    function new();
        super.new();
    endfunction
endclass

virtual class ovm_object;
endclass

class child3 #(type SUPER_CLASS=base) extends SUPER_CLASS;
    function ovm_object create(string name="");
        child3#(SUPER_CLASS) obj = new();
        if (name != "") begin
            obj.set_name(name);
        end
        return obj;
    endfunction
endclass
