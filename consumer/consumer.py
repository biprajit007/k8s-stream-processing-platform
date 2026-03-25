import json, sys
values=[]
for line in sys.stdin:
    if line.strip():
        values.append(json.loads(line)['value'])
print({'count': len(values), 'avg': sum(values)/len(values) if values else 0})
