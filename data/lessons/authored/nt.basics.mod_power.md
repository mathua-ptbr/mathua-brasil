# Exponenciação modular

A exponenciação modular calcula uma potência sem nunca formar o número inteiro completo. O método é a quadratura repetida, e é a aritmética por trás de todo criptossistema de chave pública neste domínio.

## Quadratura repetida

Escreva o expoente em binário e eleve a base ao quadrado a cada passo. Um bit igual a um multiplica o resultado corrente pelo quadrado atual, enquanto um bit igual a zero apenas avança para o próximo quadrado. Todo valor intermediário é reduzido módulo o módulo, de modo que os números permanecem pequenos.

## Reduzindo o expoente

Quando a base é coprima em relação ao módulo, o teorema de Euler permite reduzir o expoente módulo phi do módulo. O expoente reduzido fornece o mesmo resto e mantém curto o laço de quadratura repetida. O módulo e a base não são alterados pela redução.

## Multiplicando restos

Um produto de duas potências é a potência da soma dos expoentes. Reduza cada potência primeiro, multiplique os restos e reduza mais uma vez. Este é o movimento que transforma um produto longo em uma sequência curta de multiplicações modulares.

As três seções formam uma única cadeia. A primeira nomeia o objeto, a segunda realiza o cálculo e a terceira lê o resultado no contexto. A prática pede uma família de cada seção, de modo que os três movimentos permaneçam conectados.
