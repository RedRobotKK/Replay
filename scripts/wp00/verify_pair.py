"""Independent comparison of unsigned snapshot artifacts. Not release signing."""
import argparse,hashlib,json,pathlib,sys
def verify_pair(a,b,*,commit,tree,source,image,go,run_id):
    errors=[]; digests=[]
    for path,builder in ((a,'a'),(b,'b')):
        try:
            report=path/'build.json'; binary=path/'replay'
            if any(p.is_symlink() or not p.is_file() for p in (report,binary)):
                raise ValueError('missing or non-regular artifact')
            if report.stat().st_size>16384:raise ValueError('oversize report')
            if binary.stat().st_size==0:raise ValueError('empty binary')
            d=json.loads(report.read_text())
            expected={'commit':commit,'tree':tree,'source_sha256':source,'image':image,'go':go,'os':'linux','arch':'amd64','builder':builder,'run_id':run_id}
            if not isinstance(d,dict): raise ValueError('not an object')
            for k,v in expected.items():
                if d.get(k)!=v:errors.append(f'{builder}: {k} does not match trusted input')
            with binary.open('rb') as f: digest=hashlib.file_digest(f,'sha256').hexdigest()
            digests.append(digest)
            if d.get('binary_sha256')!=digest: errors.append(f'{builder}: claimed digest differs from bytes')
        except (OSError,ValueError,TypeError) as e: errors.append(f'{builder}: {e}')
    if len(digests)!=2 or digests[0]!=digests[1]: errors.append('unsigned binary bytes do not reproduce')
    return errors
def main():
    p=argparse.ArgumentParser()
    p.add_argument('a',type=pathlib.Path);p.add_argument('b',type=pathlib.Path)
    for n in ('commit','tree','source','image','go','run-id'):p.add_argument('--'+n,required=True)
    args=vars(p.parse_args())
    errors=verify_pair(**args)
    print(json.dumps({'status':'BLOCKED' if errors else 'MATCH','errors':errors,'scope':'unsigned CLI snapshot on linux/amd64 only'},indent=2))
    return bool(errors)
if __name__=='__main__':sys.exit(main())
