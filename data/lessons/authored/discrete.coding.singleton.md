# O limite de Singleton

O limite de Singleton diz que um código de comprimento \(n\), tamanho \(M\) e distância mínima \(d\) sobre um alfabeto de tamanho \(q\) satisfaz \(M\le q^{n-d+1}\). Códigos que atingem essa igualdade são chamados de MDS.

## O limite

Perfurar as últimas \(d-1\) coordenadas deve deixar palavras distintas, caso contrário duas palavras-código difeririam em no máximo \(d-1\) posições. Portanto, \(M\le q^{n-d+1}\).

## Códigos MDS

Os códigos de Reed-Solomon atingem o limite com igualdade. Seus parâmetros são ótimos para o comprimento e a distância dados.

## Consequências

O limite restringe quanta redundância é necessária. Ele é mais fraco que o limite de Hamming para algumas faixas de parâmetros e mais forte para outras.

Para verificar sua compreensão, perfure as últimas coordenadas, confira a igualdade e compare com Hamming.

O limite de Singleton é um argumento de perfuração, não de empacotamento de esferas. É a ferramenta certa quando o alfabeto é grande e a distância é o alvo do projeto.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo não se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
