# A equação de Riccati

A equação de Riccati é a equação matricial cuja solução fornece o ganho do regulador. Para um horizonte finito, ela é integrada de trás para frente no tempo e, para um horizonte infinito, torna-se uma equação algébrica.

## A forma diferencial

A matriz evolui de trás para frente a partir do peso terminal segundo uma equação diferencial quadrática. Cada passo adiciona o peso de estado e subtrai um termo que valoriza a autoridade de controle, o que mantém a matriz semidefinida positiva.

## A forma algébrica

No regime estacionário, a derivada se anula e a equação torna-se algébrica. Sua solução estabilizante é a que torna a malha fechada estável, e ela é única sob detectabilidade e estabilizabilidade.

## Resolvendo-a

A equação algébrica é resolvida por iteração, por uma decomposição de Schur da matriz hamiltoniana associada ou por um solucionador de autovalores estruturado. A abordagem hamiltoniana é preferida quando as dimensões são moderadas, pois é numericamente estável.

Para verificar seu entendimento, integre de trás para frente, iguale a derivada a zero e itere até a convergência.

A equação de Riccati é de onde vem o ganho do regulador, e sua solução estabilizante é a que uma implementação deve selecionar.
