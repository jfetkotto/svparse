
class my_class;
    int x;
endclass

module m;
    my_class obj;
    chandle ch;
    initial begin
        obj = new();
        $display("obj=%0d", obj);
        $display("obj=%0x", obj);
        $display("obj=%0o", obj);
        $display("obj=%0b", obj);
        $display("null=%0d", null);
        $display("ch=%0d", ch);
    end
endmodule
