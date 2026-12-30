# Método de Brent

O método de Brent encontra uma raiz dentro de um intervalo que contém a raiz combinando três ideias: a bissecção pela segurança, o método da secante pela velocidade e a interpolação quadrática inversa para obter uma estimativa melhor. Ele mantém a garantia da bissecção enquanto costuma convergir muito mais rápido.

## Um intervalo que contém a raiz é uma promessa

Um intervalo que contém a raiz é um intervalo cujos extremos fornecem valores da função com sinais opostos. Pelo teorema do valor intermediário, uma função contínua tem pelo menos uma raiz em seu interior. Cada passo do método de Brent mantém um intervalo válido que contém a raiz, de modo que a raiz não pode ser perdida.

A bissecção divide o intervalo pela metade a cada vez. Após \(n\) passos, a largura é a largura original dividida por \(2^n\). Isso é lento, mas certo, e é o recurso de reserva sempre que o passo mais rápido parece pouco confiável.

## Interpolação quando é seguro

O método da secante traça uma reta por dois pontos e usa sua interseção com o eixo como próxima estimativa. A interpolação quadrática inversa ajusta uma parábola por três pontos e a resolve para \(x\) em função de \(y\). Quando os pontos estão bem posicionados, esses passos saltam para perto da raiz.

O perigo é um ponto extrapolado fora do intervalo que contém a raiz ou muito próximo de um extremo. O método de Brent verifica o ponto proposto e o rejeita se ele quebrar o intervalo ou não reduzir o intervalo o suficiente. A segurança é verificada antes de se usar a velocidade.

## O recurso de reserva da bissecção

Quando a interpolação é rejeitada, o método dá um passo de bissecção. Esse passo é mais lento, mas garante progresso. A alternância entre interpolação rápida e bissecção segura é o motivo pelo qual o método de Brent é uma escolha padrão em bibliotecas numéricas.

O pior caso é a convergência linear, de ordem um, porque o recurso de reserva apenas divide o intervalo pela metade. O caso típico é superlinear, muitas vezes próximo ao do método da secante. A garantia é o que importa: o intervalo que contém a raiz encolhe a cada passo e a raiz nunca é abandonada.
