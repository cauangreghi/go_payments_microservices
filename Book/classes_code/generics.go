//versao 2 (interface{}) parece flexível, mas esconde uma bomba:
package main

func (c *Cache) Get (key string ) any {return c.items[key]}

func main() {
	var v := c.Get("velocity")
	n := v.(int) //compila. e se o valor guardado for srtring?
	// panic intercace conversion: interdace {} is string, not int
}
// The anatomy of a Generic function
func Min[T constraints.Ordered] (a,b T) T { // aqui recebemos duas variaveis do tipo T que é definifda como constraints.Ordered. Aqui nos estamos criando uma funcao minimo
	if a < b {return a} // o generics so adiciona uma peça no meio da declaracao para definir a tipagem no metodo, a peca e uma nova lista de type parameters
	return b // So entra dentro do Min um tipo que suporta as operacoes maior, menor, numero de operacoes matematicas
} // Se eu mandar algum valor que nao aceita maior ou menor nao vai aceitar
// todo uso de T no corpo da funcao tem que propagar assim como declarado
