# Condicionamento gaussiano

Condicionar uma normal multivariada em algumas coordenadas deixa as demais normais, com média linear nos valores observados.

## Fórmula

A média condicional é a média incondicional mais a covariância cruzada vezes a inversa da matriz de covariância do bloco observado vezes a observação centrada.

## Variância

A covariância condicional é o complemento de Schur do bloco observado, que não depende dos valores observados.

## Uso

As fórmulas são a base do filtro de Kalman e da regressão por processo gaussiano.

Para verificar seu entendimento, separe a matriz de covariância, forme o complemento de Schur e atualize uma estimativa de estado.

O condicionamento gaussiano é uma atualização linear com variância constante.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
