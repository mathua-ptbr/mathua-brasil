# Geração de chaves RSA

O RSA constrói uma função de porta secreta a partir da multiplicação de dois primos grandes. Publicar o produto esconde a fatoração, e a função totiente fornece o expoente inverso.

## O módulo

Escolha primos distintos p e q e publique o produto n. O módulo é público, e sua fatoração é o segredo.

## A função totiente

A função totiente de n é o produto de um menos cada primo. Ela conta as unidades módulo n e, portanto, os expoentes invertíveis módulo ela.

## O expoente privado

O expoente público e é invertível módulo a função totiente. O expoente privado d é o seu inverso, de modo que a exponenciação por d desfaz a exponenciação por e.

Para verificar seu entendimento, multiplique os primos, subtraia um de cada primo e inverta e.

A segurança do RSA repousa na lacuna entre multiplicar dois primos e fatorar o produto deles, e a função totiente é a ponte entre os dois expoentes.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, refaça-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
