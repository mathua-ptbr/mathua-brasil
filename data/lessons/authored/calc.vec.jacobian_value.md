# O jacobiano como mudança de medida

## O determinante das derivadas parciais

Mudar variáveis em várias variáveis estica área e volume, e o fator de esticamento local é o determinante da matriz das derivadas parciais, escrito \(\partial(x,y)/\partial(u,v)\).

Seu valor absoluto converte um elemento de área em um sistema de coordenadas no elemento de área no outro: \(dx\,dy = \left|\partial(x,y)/\partial(u,v)\right| du\,dv\).

## Coordenadas polares

Para \(x = r\cos\theta\) e \(y = r\sin\theta\), as derivadas parciais são \(\cos\theta\), \(\sin\theta\), \(-r\sin\theta\) e \(r\cos\theta\), e o determinante é

\[r\left(\sin^2\theta + \cos^2\theta\right) = r.\]

Assim, o fator é o próprio raio, e calculá-lo em \(r = 5\) dá 5. Longe da origem o fator nunca é zero, e na origem toda a mudança de variáveis colapsa o plano em um ponto.

## Por que o fator aparece

Um pequeno retângulo no espaço \((r, \theta)\) tem lados \(dr\) e \(r\,d\theta\): o arco traçado por um ângulo pequeno cresce com o raio, que é a geometria por trás do fator algébrico \(r\).

O jacobiano é a versão geral dessa observação. É também o que torna uma integral calculável em um sistema de coordenadas adequado à região, já que a fronteira da região pode ser constante nas novas variáveis enquanto o fator carrega a distorção.
