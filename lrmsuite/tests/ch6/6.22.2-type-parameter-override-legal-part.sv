// lrm: 6.22.2
// expect: pass
// The same module with the one illegal assignment removed.
package p1;
  typedef struct {int A;} t_1;
endpackage
typedef struct {int A;} t_2;
module sub();
  import p1::t_1;
  parameter type t_3 = int;
  parameter type t_4 = int;
  t_1 v1; t_2 v2; t_3 v3; t_4 v4;
endmodule
module top();
  typedef struct {int A;} t_6;
  sub #(.t_3(t_6)) s1 ();
  sub #(.t_3(t_6)) s2 ();
  initial begin
    s1.v1 = s2.v1;
    s1.v2 = s2.v2;
    s1.v3 = s2.v3;
    s1.v4 = s2.v4;
  end
endmodule
