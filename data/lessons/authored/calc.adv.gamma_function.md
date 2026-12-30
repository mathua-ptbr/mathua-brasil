# A função gama e sua integral

A função gama estende o fatorial a argumentos não inteiros por meio de uma integral que converge para parte real positiva.

## A definição por integral

A definição é a integral de 0 a infinito de \(t^{z-1}e^{-t}\). A exponencial faz o extremo superior convergir. A potência faz o extremo inferior convergir quando a parte real de \(z\) é positiva.

Em \(z=4\) o integrando é \(t^{3}e^{-t}\), cuja integral é 6. Isso corresponde ao fatorial de 3.

## A equação funcional

Integrando por partes, obtém-se \(\Gamma(z+1)=z\Gamma(z)\). Os termos de fronteira se anulam em ambos os extremos. O que resta é a recorrência.

Com \(\Gamma(1)=1\) a equação fornece o fatorial em todo inteiro positivo, de modo que \(\Gamma(5)=24\). Ela também estende a função para a esquerda da origem, onde aparecem polos nos inteiros não positivos.

## Valores em semi-inteiros

O valor em um meio é \(\sqrt{\pi}\), aproximadamente 1,7725. A equação então fornece \(\Gamma(3/2)=\sqrt{\pi}/2\), aproximadamente 0,8862. Ela também fornece \(\Gamma(5/2)=3\sqrt{\pi}/4\), aproximadamente 1,3293.

Cada passo multiplica pelo semi-inteiro anterior. O padrão é um produto de números ímpares sobre uma potência de 2, vezes \(\sqrt{\pi}\).

A função gama é a versão contínua do fatorial. Seus valores em semi-inteiros aparecem nos volumes de esferas e na integral beta.
