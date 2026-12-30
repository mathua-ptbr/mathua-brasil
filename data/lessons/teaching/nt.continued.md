# Frações continuadas

**Fração continuada:** \([a_0; a_1, a_2, \dots] = a_0+1/(a_1+1/(a_2+\cdots))\) com caudas inteiras positivas. Seus convergentes \(p_k/q_k\) são as melhores aproximações racionais, e a periodicidade é equivalente à irracionalidade quadrática (Lagrange).

## Resolvido: 22 sobre 7 a partir de 3 ponto e vírgula 7

Expanda \([3; 7]\) de baixo para cima:
1. Comece pela cauda: a última entrada é 7.
2. Inverta e some: \(3+1/7 = 22/7\).
3. Logo \([3; 7] = 22/7\), coincidindo com \(\pi\) dentro de 0,04 por cento.

Assim, o truncamento transforma um objeto infinito em uma fração: os convergentes são apenas expansões interrompidas.

## Resolvido: raiz de 2 repete 2 para sempre

Mostre que \(\sqrt{2} = [1; 2, 2, 2, \dots]\) por meio do resto que se regenera:
1. Separe a parte inteira: \(\sqrt{2} = 1+(\sqrt{2}-1)\) com resto menor que 1.
2. Inverta o resto: \(1/(\sqrt{2}-1) = \sqrt{2}+1 = 2+(\sqrt{2}-1)\).
3. O mesmo resto reaparece, então o dígito 2 se repete para sempre.

Assim, a autossemelhança força a periodicidade: os irracionais quadráticos se repetem porque o resto se regenera.

## Resolvido: qualidade da melhor aproximação

Os convergentes satisfazem \(|x-p_k/q_k|\) menor que \(1/(q_k q_{k+1})\). Teste \(x = \pi\) em \(22/7\) (próximo denominador 106):
1. Erro de \(22/7\): cerca de 0,00126.
2. Cota: \(1/(7 \cdot 106) = 1/742\), cerca de 0,00135.
3. O erro fica abaixo da cota, como afirmado.

Assim, os convergentes trazem certificados: cada aproximação vem com sua própria margem de erro.
