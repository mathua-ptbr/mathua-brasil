# Fatorações que revelam o posto

Uma fatoração que revela o posto expõe o posto numérico de uma matriz. Valores singulares pequenos são separados dos grandes por um limiar.

## Posto numérico

O posto numérico conta os valores singulares acima de uma tolerância. A tolerância é geralmente um múltiplo do épsilon de máquina vezes o maior valor singular.

## Fatorações

A decomposição QR com pivoteamento de colunas e a decomposição em valores singulares ambas revelam o posto. A SVD fornece a separação mais confiável.

## Truncamento

Descartar valores singulares pequenos fornece uma aproximação de posto baixo. O erro é o maior valor singular descartado.

Para verificar seu entendimento, escolha uma tolerância, pivoteie as colunas e descarte valores pequenos.

O posto é uma ideia discreta, mas o posto numérico depende de um limiar e, portanto, da escala dos dados.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e verifique o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
