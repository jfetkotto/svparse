
interface status_if;
    wire status;
    modport reader(input status);
    modport writer(output status);
endinterface

module status_consumer(status_if.reader intf, output wire observed_status);
    assign observed_status = intf.status;
endmodule

module top;
    status_if intf();
    wire observed_status;
    status_consumer u(.intf(intf), .observed_status(observed_status));
    initial $display(observed_status);
endmodule
