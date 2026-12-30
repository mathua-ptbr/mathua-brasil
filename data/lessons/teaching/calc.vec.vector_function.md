# Funções Vetoriais

Uma função vetorial associa um vetor a cada valor de um parâmetro. Ela descreve uma curva no plano ou no espaço.

## Curvas parametrizadas

Uma função vetorial tem a forma \(\mathbf r(t)=\langle x(t),y(t),z(t)\rangle\). Cada componente é uma função comum do parâmetro \(t\). A extremidade do vetor traça uma curva à medida que \(t\) varia.

Para \(\mathbf r(t)=\langle 3\cos t,3\sin t,4t\rangle\), as componentes x e y traçam uma circunferência de raio 3, enquanto a componente z sobe de forma constante. O resultado é uma hélice.

## Derivadas e velocidade

Derive uma função vetorial componente por componente: \(\mathbf r'(t)=\langle x'(t),y'(t),z'(t)\rangle\). A derivada é o vetor velocidade, tangente à curva no ponto.

Para \(\mathbf r(t)=\langle 3\cos t,3\sin t,4t\rangle\), a velocidade é \(\langle -3\sin t,3\cos t,4\rangle\). Em \(t=0\) a velocidade é \(\langle 0,3,4\rangle\), que aponta para cima e no sentido positivo do eixo y.

## Velocidade escalar e comprimento de arco

A velocidade escalar é o módulo do vetor velocidade: \(\|\mathbf r'(t)\|\). Para a hélice acima, a velocidade escalar é \(\sqrt{9\sin^2t+9\cos^2t+16}=\sqrt{25}=5\). A velocidade escalar é constante, embora a direção da velocidade mude.

O comprimento de arco de \(t=a\) a \(t=b\) é \(\int_a^b\|\mathbf r'(t)\|\,dt\). Para uma velocidade escalar constante 5 ao longo de um intervalo de comprimento 2, o comprimento de arco é 10.
