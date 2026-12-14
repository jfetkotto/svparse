
class C;
    virtual bus_intf _bus;
    function new(virtual bus_intf bus);
        _bus = bus;
    endfunction
    function void set_intf(virtual bus_intf bus);
        _bus = bus;
    endfunction
endclass

interface bus_intf;
endinterface

interface tb_intf(
    bus_intf bus
);
    C c;
    initial begin
        c = new(bus);
        c.set_intf(bus);
        c._bus = bus;
    end
endinterface

module top;
endmodule
