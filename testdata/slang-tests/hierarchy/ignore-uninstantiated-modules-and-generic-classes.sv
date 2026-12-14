
package example_pkg;
  typedef struct packed {
    bit valid;
  } message_t;

  class expected_type #(type T = int);
  endclass

  class sink #(type OWNER = int);
    function new(OWNER owner);
    endfunction
  endclass

  class unused_class #(type T = int);
    sink #(expected_type #(T)) port;
    function new();
      port = new(this);
    endfunction
  endclass
endpackage

module unused;
  example_pkg::message_t message;
  initial message.missing_field = 1'b0;
  initial undeclared = 1;
endmodule

module top;
endmodule
