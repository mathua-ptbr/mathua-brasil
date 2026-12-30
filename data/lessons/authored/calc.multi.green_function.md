# Funções de Green para o laplaciano

Uma função de Green é a resposta de um problema de contorno a uma fonte pontual unitária.

## A propriedade que a define

A função de Green de uma região satisfaz \(-\Delta G=\delta\) no interior e \(G=0\) na fronteira.

O delta é uma fonte unitária em um ponto, então \(G\) é o campo que essa fonte produz enquanto a fronteira permanece em zero. A solução de \(-\Delta u=f\) é, então, \(u(x)=\int G(x,y)f(y)\,dy\).

No plano, uma fonte de intensidade 4 na origem dá \(u=-(2/\pi)\ln r\), já que o núcleo é \(-\frac{1}{2\pi}\ln r\).

## A solução fundamental

Em todo o plano, a solução fundamental é \(-\frac{1}{2\pi}\ln r\). No espaço, é \(\frac{1}{4\pi r}\).

Ambas são singulares na origem e harmônicas em todo o resto. A constante é fixada pelo fluxo através de uma pequena esfera.

Para o núcleo no espaço, o gradiente tem comprimento \(\frac{1}{4\pi r^{2}}\), enquanto a esfera de raio \(r\) tem área \(4\pi r^{2}\), de modo que o produto é 1.

## Uma função de Green em um disco

No disco unitário, a função de Green é a solução fundamental menos uma correção que se anula na circunferência.

No centro, o núcleo é \(-\frac{1}{2\pi}\ln r\), que em \(r=0,5\) vale 0,1103. O problema \(-\Delta u=1\) tem a solução \(u=(1-r^{2})/4\), igual a 0,25 no centro.

Uma função de Green é o análogo contínuo de uma matriz inversa.
