# A atualização BFGS

O BFGS constrói uma aproximação da inversa da matriz hessiana a partir dos passos e gradientes observados, de modo que um método quase-Newton obtém informação de curvatura sem montar as derivadas segundas. A atualização é uma correção de posto dois que mantém a aproximação simétrica e positiva definida quando a condição de curvatura é satisfeita.

## Atualizando a inversa da matriz hessiana

Seja o passo s e a variação do gradiente y. A atualização adiciona dois produtos externos à aproximação inversa atual, um ao longo de s e outro ao longo do produto da aproximação com y. Os denominadores são os produtos internos de s com y e de y com a aproximação aplicada a y. Um denominador positivo mantém o resultado positivo definido.

## Testando a condição da secante

A aproximação atualizada deve levar a variação do gradiente ao passo, o que é a equação da secante. Testá-la significa multiplicar a nova matriz por y e comparar com s. A condição é exatamente o que a atualização foi construída para satisfazer, de modo que uma falha indica um erro aritmético e não uma limitação do método.

## Aplicando uma atualização de posto dois

Uma atualização de posto dois altera a matriz ao longo de duas direções em vez de uma. A correção BFGS é exatamente dessa forma, e é por isso que ela pode adicionar informação de curvatura sem destruir a aproximação existente. Aplicá-la a um vetor custa alguns produtos internos e operações vetoriais, nunca uma fatoração de matriz.

O BFGS é o compromisso prático entre a descida do gradiente e o método de Newton. Ele mantém o custo por iteração baixo enquanto recupera curvatura suficiente para convergir rapidamente em problemas suaves.
