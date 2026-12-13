// lrm: 6.8 6.20.3 18.17 23.11 33.4
// expect: pass
// Line breaks carry no meaning: names may follow one another across lines.
package p;
  typedef logic my_t;
endpackage

interface ifc;
endinterface

module sub #(parameter int W = 1) (input logic i);
endmodule

module top;
  import p::*;
  typedef
    my_t
    t_t;
  t_t
    a;
  p::my_t
    b
    [2];
  my_t [1:0]
    c,
    d;
  localparam type T1 =
    logic;
  localparam type T2 = logic
    signed
    [3:0];
  localparam type T3 = int
    unsigned,
    T4 = p
    ::my_t;
  localparam type T5 = virtual
    interface
    ifc;
  localparam type T6 = struct packed
  {
    logic f;
  };
  localparam type T7 = enum
    logic [1:0]
    {A, B};
  wire my_t
    e;
  wire
    my_t
    f;
  logic
    g;
  assign g =
    a;
  localparam int W0 = 1;
  localparam int N =
    W0;
  sub
    #(.W(2))
    u0
    (.i(a));
  sub
    u1 (.i(a));

  initial
    randsequence(main)
      main : first
             second
             ;
      first : { };
      second : { };
    endsequence
endmodule

module chk;
endmodule

bind top
  chk u_chk ();

config cfg;
  design work.top;
  default liblist work
    other;
endconfig
