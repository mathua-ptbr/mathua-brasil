# Certificados duais

Um certificado dual é um ponto viável do dual cujo valor comprova um limitante para o ótimo primal. Quando o limitante coincide com um valor primal, o certificado prova a otimalidade.

## O limitante

A dualidade fraca diz que todo valor viável do dual limita um problema de minimização por baixo. Um certificado é, portanto, uma prova verificável de um limitante, e não uma afirmação sobre um algoritmo.

## A folga

Se um ponto viável do primal e um certificado dual tiverem o mesmo valor, ambos são ótimos. A folga é a única quantidade que precisa ser verificada.

## Certificados na prática

Os solucionadores retornam um certificado junto com a solução. Um certificado ligeiramente inviável é um aviso numérico, e não uma prova.

Para verificar seu entendimento, calcule o valor da função objetivo dual, compute a folga e teste um certificado.

Um certificado transforma uma resposta em uma verificação: substitua, calcule e compare.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
