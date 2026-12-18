
class B0 #(int P = 3);
endclass

class C #(int Q = 1);
endclass

class B1 extends B0#(5);
    bit [this.P-1:0] v;
    C#(this.P) h;
endclass
